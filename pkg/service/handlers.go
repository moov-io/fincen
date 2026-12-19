package service

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	batch "github.com/moov-io/fincen/pkg/batch"
	"github.com/moov-io/fincen/pkg/schema"
)

const (
	DisableValidateAttrs = "disable_attrs"
	GenerateAttrs        = "generate_attrs"
	XSD                  = "xsd"
	Format               = "format"
	JsonFormat           = "json"
	XmlFormat            = "xml"
)

type Response struct {
	Code    int
	Message string
	Format  string
	Report  *batch.EFilingBatchXML

	// XSDErrors holds the official schema errors when xsd=true and the file does not pass.
	XSDErrors schema.Errors
}

// HandlerOption changes how ConfigureHandlers sets up the handlers.
type HandlerOption func(*handlerConfig)

type handlerConfig struct {
	maxUploadBytes int64
}

// WithMaxUploadBytes sets the maximum size, in bytes, of a request body on
// /validator and /reformat. The server returns 413 Request Entity Too Large
// for a larger body. A value of 0 or less uses DefaultMaxUploadBytes.
func WithMaxUploadBytes(n int64) HandlerOption {
	return func(cfg *handlerConfig) {
		if n > 0 {
			cfg.maxUploadBytes = n
		}
	}
}

// ConfigureHandlers adds the HTTP routes to r. Without options, the request
// body on /validator and /reformat is limited to DefaultMaxUploadBytes.
func ConfigureHandlers(r *mux.Router, opts ...HandlerOption) error {
	cfg := handlerConfig{maxUploadBytes: DefaultMaxUploadBytes}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	r.HandleFunc("/ping", ping).Methods("GET")
	r.HandleFunc("/validator", limitUploadSize(cfg.maxUploadBytes, validator)).Methods("POST")
	r.HandleFunc("/reformat", limitUploadSize(cfg.maxUploadBytes, reformat)).Methods("POST")
	return nil
}

// uploadLimitKey is the context key of the upload limit of a request.
type uploadLimitKey struct{}

// uploadLimitFromContext returns the upload limit that limitUploadSize set
// for the request. It returns DefaultMaxUploadBytes when the request has no
// upload limit.
func uploadLimitFromContext(ctx context.Context) int64 {
	if n, ok := ctx.Value(uploadLimitKey{}).(int64); ok && n > 0 {
		return n
	}
	return DefaultMaxUploadBytes
}

// limitUploadSize stops a request body that is larger than maxBytes.
// The handler does not read more than maxBytes of the body.
func limitUploadSize(maxBytes int64, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(context.WithValue(r.Context(), uploadLimitKey{}, maxBytes))
		if r.ContentLength > maxBytes {
			writeTooLarge(w, maxBytes)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		next(w, r)
	}
}

func writeTooLarge(w http.ResponseWriter, maxBytes int64) {
	write(w, Response{
		Code:    http.StatusRequestEntityTooLarge,
		Message: fmt.Sprintf("request body is larger than the limit of %d bytes", maxBytes),
	})
}

// writeInputError writes 413 when the request body was larger than the limit,
// and 400 for other errors.
func writeInputError(w http.ResponseWriter, err error) {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		writeTooLarge(w, maxErr.Limit)
		return
	}
	write(w, Response{Code: http.StatusBadRequest, Message: err.Error()})
}

// health - health check
func ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("PONG"))
}

func validator(w http.ResponseWriter, r *http.Request) {
	buf, err := getInputFileFromRequest(r)
	if err != nil {
		writeInputError(w, err)
		return
	}

	reportXml, err := batch.CreateReportWithBuffer(buf)
	if err != nil {
		// The input is not an XML or JSON batch report.
		write(w, Response{Code: http.StatusBadRequest, Message: err.Error()})
		return
	}

	var args []string
	if getFormBoolValue(r, DisableValidateAttrs) {
		args = append(args, "true")
	}

	err = reportXml.Validate(args...)

	// Official schema validation is optional. Send xsd=true to use it.
	var xsdErrors schema.Errors
	if getFormBoolValue(r, XSD) {
		xerr := schema.Validate(buf)
		if errors.Is(xerr, schema.ErrNotXML) || errors.Is(xerr, schema.ErrAcknowledgement) {
			// Schema validation does not apply to this input.
			write(w, Response{Code: http.StatusBadRequest, Message: xerr.Error()})
			return
		}
		errors.As(xerr, &xsdErrors)
		err = errors.Join(err, xerr)
	}

	if err != nil {
		// The report was read, but it does not pass validation.
		write(w, Response{Code: http.StatusUnprocessableEntity, Message: err.Error(), XSDErrors: xsdErrors})
		return
	}

	write(w, Response{Code: http.StatusOK, Message: "valid file"})
}

func reformat(w http.ResponseWriter, r *http.Request) {
	buf, err := getInputFileFromRequest(r)
	if err != nil {
		writeInputError(w, err)
		return
	}

	reportXml, err := batch.CreateReportWithBuffer(buf)
	if err != nil {
		// The input is not an XML or JSON batch report.
		write(w, Response{Code: http.StatusBadRequest, Message: err.Error()})
		return
	}

	if getFormBoolValue(r, GenerateAttrs) {
		err = reportXml.GenerateAttrs()
	}

	if err != nil {
		write(w, Response{Code: http.StatusUnprocessableEntity, Message: err.Error()})
		return
	}

	format := XmlFormat
	if getFromStringValue(r, Format) == JsonFormat {
		format = JsonFormat
	}

	write(w, Response{Code: http.StatusOK, Format: format, Report: reportXml})
}

func write(w http.ResponseWriter, response Response) {
	contentType := "application/json; charset=utf-8"
	if response.Report != nil && response.Format == XmlFormat {
		contentType = "application/xml; charset=utf-8"
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(response.Code)

	if response.Report != nil {
		if response.Format == XmlFormat {
			enc := xml.NewEncoder(w)
			defer enc.Close()
			enc.Encode(response.Report)
		} else {
			json.NewEncoder(w).Encode(response.Report)
		}
		return
	}

	if response.Code == http.StatusOK {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": response.Message,
		})
	} else {
		body := map[string]interface{}{
			"error": response.Message,
		}
		if len(response.XSDErrors) > 0 {
			body["xsd_errors"] = response.XSDErrors
		}
		json.NewEncoder(w).Encode(body)
	}
}

func getInputFileFromRequest(r *http.Request) ([]byte, error) {
	// Keep the file parts in memory. By default, ParseMultipartForm writes a
	// file part that is larger than 32 MiB to a temporary file in the
	// directory that os.TempDir returns. The scratch Docker image does not
	// have that directory, so an upload that is larger than 32 MiB fails when
	// the upload limit is larger than 32 MiB. Use the upload limit of the
	// request as the memory limit. limitUploadSize rejects a request body
	// that is larger than this limit, so the file part stays in memory. The
	// file is copied into memory below.
	if err := r.ParseMultipartForm(uploadLimitFromContext(r.Context())); err != nil {
		return nil, err
	}

	inputFile, _, err := r.FormFile("input")
	if err != nil {
		return nil, err
	}
	defer inputFile.Close()

	var input bytes.Buffer
	if _, err = io.Copy(&input, inputFile); err != nil {
		return nil, err
	}

	return input.Bytes(), nil
}

func getFormBoolValue(r *http.Request, name string) bool {
	value := r.FormValue(name)

	ret, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}

	return ret
}

func getFromStringValue(r *http.Request, name string) string {
	return r.FormValue(name)
}
