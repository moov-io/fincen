// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

// Package schema validates FinCEN XML batch files against the official
// FinCEN BSA XML 2.0 batch schemas. The schema files are in data/xsd.
//
// Schema validation is optional. The Validate() method on batch reports
// (package batch) checks the library's field and attribute rules only, and
// does not call this package. To use both checks:
//
//	report, err := batch.CreateReportWithBuffer(buf)
//	// ...
//	if err := report.Validate(); err != nil { /* field errors */ }
//	if err := schema.Validate(buf); err != nil { /* schema errors */ }
//
// A file that passes both checks can still be rejected by FinCEN, because
// the BSA E-Filing System also applies business rules.
package schema

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/cB-Sigma/xsd"
	"github.com/moov-io/fincen"
	schemafiles "github.com/moov-io/fincen/data/xsd"
)

// ErrUnknownForm is returned by Validate and ValidateForm when there is no bundled
// batch schema for the form type.
var ErrUnknownForm = errors.New("no official batch schema for this form type")

// ErrNotXML is returned by Validate and ValidateForm when the input is not an XML document.
// Schema validation applies only to XML batch files, not to JSON.
var ErrNotXML = errors.New("schema validation needs an XML batch file")

// Issue is one error that the official schema validation found.
type Issue struct {
	// Line is the line number in the document, or 0 if it is not known.
	Line int `json:"line,omitempty"`
	// Path is the location of the element in the document, for example /fc2:EFilingBatchXML/fc2:Activity.
	Path string `json:"path,omitempty"`
	// Message tells what is wrong.
	Message string `json:"message"`
}

func (i Issue) String() string {
	var b strings.Builder
	if i.Line > 0 {
		fmt.Fprintf(&b, "line %d: ", i.Line)
	}
	if i.Path != "" {
		b.WriteString(i.Path)
		b.WriteString(": ")
	}
	b.WriteString(i.Message)
	return b.String()
}

// Errors is returned by Validate and ValidateForm when the document does not pass
// validation against the official FinCEN batch schema.
type Errors []Issue

func (e Errors) Error() string {
	const shown = 10

	parts := make([]string, 0, shown+1)
	for i, issue := range e {
		if i == shown {
			parts = append(parts, fmt.Sprintf("and %d more", len(e)-shown))
			break
		}
		parts = append(parts, issue.String())
	}
	return "official schema validation failed: " + strings.Join(parts, "; ")
}

// xsdFiles maps each form type to its official batch schema file.
var xsdFiles = map[string]string{
	fincen.Report112: "EFL_CTRXBatchSchema.xsd",
	fincen.Report111: "EFL_SARXBatchSchema.xsd",
	fincen.Report110: "EFL_DOEPXBatchSchema.xsd",
	fincen.Report114: "EFL_FBARXBatchSchema.xsd",
	fincen.Form8300:  "EFL_8300XBatchSchema.xsd",
}

// The official schema files refer to remote locations. Some of these
// locations do not resolve. These prefixes map them to the bundled files,
// the same as data/xsd/catalog.xml does for xmllint.
var xsdRemotePrefixes = []string{
	"https://www.fincen.gov/system/files/schema/base/",
	"https://www.fincen.gov/sites/default/files/schema/base/",
}

var xsdRemoteFiles = map[string]string{
	"https://www.fincen.gov/codes": "FinCENReferenceCodes.xsd",
}

type loadedSchema struct {
	once   sync.Once
	schema *xsd.Schema
	err    error
}

var xsdCache sync.Map // form type -> *loadedSchema

func fetchBundledSchema(fsys fs.FS) func(string) ([]byte, error) {
	return func(url string) ([]byte, error) {
		if name, ok := xsdRemoteFiles[url]; ok {
			return fs.ReadFile(fsys, name)
		}
		for _, prefix := range xsdRemotePrefixes {
			if name, ok := strings.CutPrefix(url, prefix); ok {
				return fs.ReadFile(fsys, path.Clean(name))
			}
		}
		// Do not read from the network.
		return nil, fmt.Errorf("no bundled copy of schema %s", url)
	}
}

func loadXSD(formType string) (*xsd.Schema, error) {
	file, ok := xsdFiles[formType]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownForm, formType)
	}

	v, _ := xsdCache.LoadOrStore(formType, &loadedSchema{})
	ls := v.(*loadedSchema)
	ls.once.Do(func() {
		var fsys fs.FS = schemafiles.FS
		ls.schema, ls.err = xsd.LoadWith(fsys, xsd.LoadOptions{Fetch: fetchBundledSchema(fsys)}, file)
		if ls.err != nil {
			ls.err = fmt.Errorf("loading official schema %s: %w", file, ls.err)
		}
	})
	return ls.schema, ls.err
}

// ErrAcknowledgement is returned by Validate for an acknowledgement file.
// FinCEN does not publish a batch schema for acknowledgements.
var ErrAcknowledgement = errors.New("schema validation does not apply to acknowledgement files")

// Validate validates an XML batch file against the official FinCEN batch
// schema for its form type. The form type comes from the FormTypeCode
// element of the file. See ValidateForm.
func Validate(buf []byte) error {
	var head struct {
		StatusCode   string `xml:"StatusCode,attr"`
		FormTypeCode string `xml:"FormTypeCode"`
	}
	if err := xml.Unmarshal(buf, &head); err != nil {
		return ErrNotXML
	}
	if head.StatusCode == "A" {
		return ErrAcknowledgement
	}
	return ValidateForm(head.FormTypeCode, buf)
}

// ValidateForm validates an XML batch file against the official FinCEN batch
// schema (BSA XML 2.0) for formType. The schema files are bundled with the
// module (see data/xsd), so validation does not use the network.
//
// formType is one of fincen.Report112 (CTRX), fincen.Report111 (SARX),
// fincen.Report110 (DOEPX), fincen.Report114 (FBARX) or fincen.Form8300 (8300X).
//
// ValidateForm returns Errors when the document does not pass schema
// validation. It does not do the field and attribute checks of the
// Validate() method on batch reports. A file that passes both checks can
// still be rejected by FinCEN, because the BSA E-Filing System also applies
// business rules.
func ValidateForm(formType string, buf []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(buf), []byte("<")) {
		return ErrNotXML
	}

	s, err := loadXSD(formType)
	if err != nil {
		return err
	}

	err = s.Validate(buf)
	if err == nil {
		return nil
	}

	var verrs *xsd.Errors
	if !errors.As(err, &verrs) {
		return err
	}

	out := make(Errors, 0, len(*verrs))
	for _, issue := range *verrs {
		out = append(out, Issue{Line: issue.Line, Path: issue.Path, Message: issue.Msg})
	}
	return out
}
