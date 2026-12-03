// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// The /validator and /reformat endpoints accept batch files and acknowledgement files.
func TestHandlersAcceptBatchAndAcknowledgementFiles(t *testing.T) {
	forms := []string{"8300", "ctr", "doep", "fbar", "sar"}

	for _, form := range forms {
		for _, kind := range []string{"batch", "acknowledgement"} {
			name := form + "_" + kind + ".xml"
			input := readSample(t, name)

			t.Run(name+" validator", func(t *testing.T) {
				rec := postMultipart(t, "/validator", nil, input)
				require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
				require.JSONEq(t, `{"status":"valid file"}`, rec.Body.String())
			})

			t.Run(name+" reformat xml", func(t *testing.T) {
				rec := postMultipart(t, "/reformat", nil, input)
				require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
				require.Equal(t, "application/xml; charset=utf-8", rec.Result().Header.Get("Content-Type"))
				if kind == "batch" {
					require.Contains(t, rec.Body.String(), "<fc2:EFilingBatchXML")
				} else {
					require.Contains(t, rec.Body.String(), "<EFilingBatchXML")
					require.Contains(t, rec.Body.String(), "<EFilingSubmissionXML")
					require.NotContains(t, rec.Body.String(), "fc2:")
				}
			})

			t.Run(name+" reformat json", func(t *testing.T) {
				rec := postMultipart(t, "/reformat", map[string]string{Format: JsonFormat}, input)
				require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
				require.Equal(t, "application/json; charset=utf-8", rec.Result().Header.Get("Content-Type"))

				var body map[string]interface{}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
				if kind == "batch" {
					require.NotEmpty(t, body["Activity"])
				} else {
					require.NotEmpty(t, body["EFilingSubmissionXML"])
				}
			})
		}
	}
}
