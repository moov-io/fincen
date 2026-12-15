// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package batch

import (
	"encoding/xml"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/suspicious_activity"
	"github.com/stretchr/testify/require"
)

func TestSARXMarshalEmitsZeroAttachmentCounts(t *testing.T) {
	r := NewReport(fincen.Report111)
	r.ActivityCount = 1
	r.PartyCount = 1
	r.TotalAmount = 0
	r.ActivityAttachmentCount = 0
	r.AttachmentCount = 0

	out, err := xml.Marshal(r)
	require.NoError(t, err)
	body := string(out)
	require.Contains(t, body, `ActivityAttachmentCount="0"`)
	require.Contains(t, body, `AttachmentCount="0"`)
}

func TestSARXReformatSampleEmitsAttachmentCounts(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "sar_batch.xml"))
	require.NoError(t, err)

	r, err := CreateReportWithBuffer(buf)
	require.NoError(t, err)
	require.Equal(t, fincen.Report111, r.FormTypeCode)
	require.NoError(t, r.GenerateAttrs())

	out, err := xml.Marshal(r)
	require.NoError(t, err)
	body := string(out)
	require.Contains(t, body, "ActivityAttachmentCount=")
	require.Contains(t, body, "AttachmentCount=")
	require.NotContains(t, body, `ActivityAttachmentCount=""`)
	// The sample has no attachments, so both values are zero and must still appear.
	require.True(t, strings.Contains(body, `ActivityAttachmentCount="0"`) || r.ActivityAttachmentCount > 0)
	require.True(t, strings.Contains(body, `AttachmentCount="0"`) || r.AttachmentCount > 0)
}

// The SAR XML user guide defines ActivityAttachmentCount and AttachmentCount
// from the <OriginalAttachmentFileName> elements recorded in the batch.
func TestGenerateAttrsCountsSARXAttachments(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "sar_batch.xml"))
	require.NoError(t, err)

	r, err := CreateReportWithBuffer(buf)
	require.NoError(t, err)
	require.Len(t, r.Activity, 1)

	first, ok := r.Activity[0].(*suspicious_activity.ActivityType)
	require.True(t, ok)
	first.ActivitySupportDocument = &suspicious_activity.ActivitySupportDocumentType{
		SeqNum:                     3,
		OriginalAttachmentFileName: "FinCEN SAR_Attachment.csv",
	}

	// The header of the sample tells 0 attachments.
	require.ErrorContains(t, r.Validate(), "ActivityAttachmentCount")
	require.NoError(t, r.GenerateAttrs())
	require.Equal(t, int64(1), r.ActivityAttachmentCount)
	require.Equal(t, int64(1), r.AttachmentCount)
	require.NoError(t, r.Validate())

	// A second SAR without an attachment.
	second := *first
	second.ActivitySupportDocument = nil
	r.Activity = append(r.Activity, &second)

	require.NoError(t, r.GenerateAttrs())
	require.Equal(t, int64(2), r.ActivityCount)
	require.Equal(t, int64(1), r.ActivityAttachmentCount)
	require.Equal(t, int64(1), r.AttachmentCount)
	require.NoError(t, r.validateAttrs())

	// A wrong count must fail.
	r.AttachmentCount = 0
	require.Error(t, r.validateAttrs())
	r.AttachmentCount = 1
	r.ActivityAttachmentCount = 2
	require.Error(t, r.validateAttrs())

	r.ActivityAttachmentCount = 1
	out, err := xml.Marshal(r)
	require.NoError(t, err)
	require.Contains(t, string(out), ` ActivityAttachmentCount="1"`)
	require.Contains(t, string(out), ` AttachmentCount="1"`)
}
