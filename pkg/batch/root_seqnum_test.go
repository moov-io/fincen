// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package batch

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"os"
	"path"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/schema"
	"github.com/stretchr/testify/require"
)

// rootSeqNum returns the SeqNum attribute of the root element of buf.
// The second value is false when the root element has no SeqNum attribute.
func rootSeqNum(t *testing.T, buf []byte) (string, bool) {
	t.Helper()

	dec := xml.NewDecoder(bytes.NewReader(buf))
	for {
		tok, err := dec.Token()
		require.NoError(t, err)

		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		for _, attr := range start.Attr {
			if attr.Name.Local == "SeqNum" {
				return attr.Value, true
			}
		}
		return "", false
	}
}

// The official batch schemas do not allow SeqNum on the root element, so
// the XML output of a batch file does not have it. The JSON output keeps it.
func TestReformatBatchOmitsRootSeqNum(t *testing.T) {
	for name, form := range batchSampleForms {
		t.Run(name, func(t *testing.T) {
			buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", name))
			require.NoError(t, err)

			buf = bytes.Replace(buf, []byte("<fc2:EFilingBatchXML "), []byte(`<fc2:EFilingBatchXML SeqNum="7" `), 1)
			seq, found := rootSeqNum(t, buf)
			require.True(t, found)
			require.Equal(t, "7", seq)

			// The schema does not accept the input file.
			require.Error(t, schema.ValidateForm(form, buf))

			r, err := CreateReportWithBuffer(buf)
			require.NoError(t, err)
			require.Equal(t, fincen.SeqNumber(7), r.SeqNum)

			out, err := xml.MarshalIndent(r, "", "  ")
			require.NoError(t, err)
			_, found = rootSeqNum(t, out)
			require.False(t, found)
			require.NoError(t, schema.ValidateForm(form, out))

			// The Go value is not changed by the write.
			require.Equal(t, fincen.SeqNumber(7), r.SeqNum)

			js, err := json.Marshal(r)
			require.NoError(t, err)
			var root struct{ SeqNum int64 }
			require.NoError(t, json.Unmarshal(js, &root))
			require.Equal(t, int64(7), root.SeqNum)
		})
	}
}

// Acknowledgement files keep SeqNum on the root element.
func TestReformatAcknowledgementKeepsRootSeqNum(t *testing.T) {
	for _, name := range []string{"ctr_acknowledgement.xml", "sar_acknowledgement.xml"} {
		t.Run(name, func(t *testing.T) {
			buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", name))
			require.NoError(t, err)

			r, err := CreateReportWithBuffer(buf)
			require.NoError(t, err)

			out, err := xml.Marshal(r)
			require.NoError(t, err)
			seq, found := rootSeqNum(t, out)
			require.True(t, found)
			require.Equal(t, "1", seq)
		})
	}
}
