package service

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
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

// configure handlers
func ConfigureHandlers(r *mux.Router) error {
	r.HandleFunc("/ping", ping).Methods("GET")
	r.HandleFunc("/validator", validator).Methods("POST")
	r.HandleFunc("/reformat", reformat).Methods("POST")
	return nil
}

// health - health check
func ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("PONG"))
}

func validator(w http.ResponseWriter, r *http.Request) {
	buf, err := getInputFileFromRequest(r)
	if err != nil {
		write(w, Response{Code: http.StatusBadRequest, Message: err.Error()})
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
		write(w, Response{Code: http.StatusBadRequest, Message: err.Error()})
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
