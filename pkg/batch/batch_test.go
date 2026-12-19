// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package batch

import (
	"encoding/xml"
	"os"
	"path"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/currency_transaction"
	"github.com/stretchr/testify/require"
)

// validating elements
var (
	_ fincen.Element = (*EFilingBatchXML)(nil)
	_ fincen.Element = (*EFilingSubmissionXML)(nil)
	_ fincen.Element = (*EFilingActivityXML)(nil)
	_ fincen.Element = (*EFilingActivityErrorXML)(nil)
)

type emptyElementActivity struct{}

func (r *emptyElementActivity) Validate(args ...string) error {
	return nil
}

func (r *emptyElementActivity) SetSeqNumber(number fincen.SeqNumber) error {
	return nil
}

func (r *emptyElementActivity) FormTypeCode() string {
	return ""
}

func (r *emptyElementActivity) TotalAmount() float64 {
	return 0
}

func (r *emptyElementActivity) PartyCount(args ...string) int64 {
	return 0
}

func TestAcknowledgement(t *testing.T) {
	t.Run("FinCEN SAR XML Acknowledgement", func(t *testing.T) {
		buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "sar_acknowledgement.xml"))
		require.NoError(t, err)

		batch := EFilingBatchXML{}
		err = xml.Unmarshal(buf, &batch)
		require.NoError(t, err)
		require.NotNil(t, batch.EFilingSubmissionXML)
		require.Equal(t, 3, len(batch.EFilingSubmissionXML.EFilingActivityXML))

		require.Equal(t, "A", batch.StatusCode)

		require.Equal(t, fincen.SeqNumber(2), batch.EFilingSubmissionXML.SeqNum)
		require.Equal(t, "A", batch.EFilingSubmissionXML.StatusCode)

		activity := batch.EFilingSubmissionXML.EFilingActivityXML[0]

		require.Equal(t, fincen.SeqNumber(3), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053784"), activity.BSAID)
		require.Equal(t, 2, len(activity.EFilingActivityErrorXML))

		errorXML := activity.EFilingActivityErrorXML[0]
		require.Equal(t, fincen.RestrictString4000("EFilingBatchXML/Activity[1]/Party[25]/PartyIdentification[49]/PartyIdentificationNumberText"), *errorXML.ErrorContextText)
		require.Equal(t, fincen.RestrictString512("PartyIdentificationNumberText"), *errorXML.ErrorElementNameText)
		require.Equal(t, fincen.RestrictString50("WARN"), *errorXML.ErrorLevelText)
		require.Equal(t, fincen.RestrictString525("The value recorded for the EIN or SSN/ITIN is an invalid number string."), *errorXML.ErrorText)
		require.Equal(t, fincen.RestrictString50("C21"), *errorXML.ErrorTypeCode)

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[1]

		require.Equal(t, fincen.SeqNumber(6), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053785"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[2]

		require.Equal(t, fincen.SeqNumber(8), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053786"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		require.Nil(t, batch.Validate())
	})

	t.Run("FinCEN CTR XML Acknowledgement", func(t *testing.T) {
		buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "ctr_acknowledgement.xml"))
		require.NoError(t, err)

		batch := EFilingBatchXML{}
		err = xml.Unmarshal(buf, &batch)
		require.NoError(t, err)
		require.NotNil(t, batch.EFilingSubmissionXML)
		require.Equal(t, 3, len(batch.EFilingSubmissionXML.EFilingActivityXML))

		require.Equal(t, "A", batch.StatusCode)

		require.Equal(t, fincen.SeqNumber(2), batch.EFilingSubmissionXML.SeqNum)
		require.Equal(t, "A", batch.EFilingSubmissionXML.StatusCode)

		activity := batch.EFilingSubmissionXML.EFilingActivityXML[0]

		require.Equal(t, fincen.SeqNumber(3), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000000000001"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		errorXML := activity.EFilingActivityErrorXML[0]
		require.Equal(t, fincen.RestrictString4000("EFilingBatchXML/Activity[1]/Party[218]/Address[232]/RawZIPCode"), *errorXML.ErrorContextText)
		require.Equal(t, fincen.RestrictString512("RawZIPCode"), *errorXML.ErrorElementNameText)
		require.Equal(t, fincen.RestrictString50("WARN"), *errorXML.ErrorLevelText)
		require.Equal(t, fincen.RestrictString525("The value recorded contains non-numeric characters or is in an invalid format and the country is US."), *errorXML.ErrorText)
		require.Equal(t, fincen.RestrictString50("F18"), *errorXML.ErrorTypeCode)

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[1]

		require.Equal(t, fincen.SeqNumber(5), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000000000002"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[2]

		require.Equal(t, fincen.SeqNumber(7), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000000000003"), activity.BSAID)
		require.Equal(t, 2, len(activity.EFilingActivityErrorXML))

		require.Nil(t, batch.Validate())
	})

	t.Run("FinCEN 8300 XML Acknowledgement", func(t *testing.T) {
		buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "8300_acknowledgement.xml"))
		require.NoError(t, err)

		batch := EFilingBatchXML{}
		err = xml.Unmarshal(buf, &batch)
		require.NoError(t, err)
		require.NotNil(t, batch.EFilingSubmissionXML)
		require.Equal(t, 3, len(batch.EFilingSubmissionXML.EFilingActivityXML))

		require.Equal(t, "A", batch.StatusCode)

		require.Equal(t, fincen.SeqNumber(2), batch.EFilingSubmissionXML.SeqNum)
		require.Equal(t, "A", batch.EFilingSubmissionXML.StatusCode)

		activity := batch.EFilingSubmissionXML.EFilingActivityXML[0]

		require.Equal(t, fincen.SeqNumber(3), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053784"), activity.BSAID)
		require.Equal(t, 2, len(activity.EFilingActivityErrorXML))

		errorXML := activity.EFilingActivityErrorXML[0]
		require.Equal(t, fincen.RestrictString4000("EFilingBatchXML/Activity[1]/Party[25]/PartyIdentification[49]/OtherIssuerStateText"), *errorXML.ErrorContextText)
		require.Equal(t, fincen.RestrictString512("PartyIdentificationNumberText"), *errorXML.ErrorElementNameText)
		require.Equal(t, fincen.RestrictString50("WARN"), *errorXML.ErrorLevelText)
		require.Equal(t, fincen.RestrictString525("The element is not recorded or does not contain a value and the PartyIdentificationTypeCode is equal to 5 (Driver’s License/State ID), 6 (Passport), 7 (Alien registration), or 999 (Other)."), *errorXML.ErrorText)
		require.Equal(t, fincen.RestrictString50("P05"), *errorXML.ErrorTypeCode)

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[1]

		require.Equal(t, fincen.SeqNumber(6), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053785"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[2]

		require.Equal(t, fincen.SeqNumber(8), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053786"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		require.Nil(t, batch.Validate())
	})

	t.Run("FinCEN DOEP XML Acknowledgement", func(t *testing.T) {
		buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "doep_acknowledgement.xml"))
		require.NoError(t, err)

		batch := EFilingBatchXML{}
		err = xml.Unmarshal(buf, &batch)
		require.NoError(t, err)
		require.NotNil(t, batch.EFilingSubmissionXML)
		require.Equal(t, 3, len(batch.EFilingSubmissionXML.EFilingActivityXML))

		require.Equal(t, "A", batch.StatusCode)

		require.Equal(t, fincen.SeqNumber(2), batch.EFilingSubmissionXML.SeqNum)
		require.Equal(t, "A", batch.EFilingSubmissionXML.StatusCode)

		activity := batch.EFilingSubmissionXML.EFilingActivityXML[0]

		require.Equal(t, fincen.SeqNumber(3), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053784"), activity.BSAID)
		require.Equal(t, 2, len(activity.EFilingActivityErrorXML))

		errorXML := activity.EFilingActivityErrorXML[0]
		require.Equal(t, fincen.RestrictString4000("EFilingBatchXML/Activity[1]/Party[25]/PartyName[30]/RawIndividualFirstName"), *errorXML.ErrorContextText)
		require.Equal(t, fincen.RestrictString512("RawIndividualFirstName"), *errorXML.ErrorElementNameText)
		require.Equal(t, fincen.RestrictString50("WARN"), *errorXML.ErrorLevelText)
		require.Equal(t, fincen.RestrictString525("The exempt person is an individual and first name is not provided."), *errorXML.ErrorText)
		require.Equal(t, fincen.RestrictString50("P02"), *errorXML.ErrorTypeCode)

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[1]

		require.Equal(t, fincen.SeqNumber(6), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053785"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[2]

		require.Equal(t, fincen.SeqNumber(8), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000055053786"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		require.Nil(t, batch.Validate())
	})

	t.Run("FinCEN FBAR XML Acknowledgement", func(t *testing.T) {
		buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "fbar_acknowledgement.xml"))
		require.NoError(t, err)

		batch := EFilingBatchXML{}
		err = xml.Unmarshal(buf, &batch)
		require.NoError(t, err)
		require.NotNil(t, batch.EFilingSubmissionXML)
		require.Equal(t, 3, len(batch.EFilingSubmissionXML.EFilingActivityXML))

		require.Equal(t, "A", batch.StatusCode)

		require.Equal(t, fincen.SeqNumber(2), batch.EFilingSubmissionXML.SeqNum)
		require.Equal(t, "A", batch.EFilingSubmissionXML.StatusCode)

		activity := batch.EFilingSubmissionXML.EFilingActivityXML[0]

		require.Equal(t, fincen.SeqNumber(3), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000000000001"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		errorXML := activity.EFilingActivityErrorXML[0]
		require.Equal(t, fincen.RestrictString4000("EFilingBatchXML/Activity[1]/Party[3]/Address[1]/RawStateCodeText"), *errorXML.ErrorContextText)
		require.Equal(t, fincen.RestrictString512("RawStateCodeText"), *errorXML.ErrorElementNameText)
		require.Equal(t, fincen.RestrictString50("WARN"), *errorXML.ErrorLevelText)
		require.Equal(t, fincen.RestrictString525("The element is not recorded or does not contain a value and the associated country is US, CA, MX, or a U.S. Territory."), *errorXML.ErrorText)
		require.Equal(t, fincen.RestrictString50("C33"), *errorXML.ErrorTypeCode)

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[1]

		require.Equal(t, fincen.SeqNumber(5), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000000000002"), activity.BSAID)
		require.Equal(t, 1, len(activity.EFilingActivityErrorXML))

		activity = batch.EFilingSubmissionXML.EFilingActivityXML[2]

		require.Equal(t, fincen.SeqNumber(7), activity.SeqNum)
		require.Equal(t, fincen.RestrictNumeric14("31000000000003"), activity.BSAID)
		require.Equal(t, 2, len(activity.EFilingActivityErrorXML))

		require.Nil(t, batch.Validate())
	})

}

func TestBatch(t *testing.T) {
	samples := map[string]string{
		"8300_batch.xml": "FinCEN 8300 XML Batch",
		"ctr_batch.xml":  "FinCEN CTR XML Batch",
		"doep_batch.xml": "FinCEN DOEP XML Batch",
		"fbar_batch.xml": "FinCEN FBAR XML Batch",
		"sar_batch.xml":  "FinCEN SAR XML Batch",
	}

	for name, description := range samples {
		t.Run(description, func(t *testing.T) {
			buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", name))
			require.NoError(t, err)

			batch := NewReport()
			err = xml.Unmarshal(buf, &batch)
			require.NoError(t, err)

			err = batch.Validate()
			require.NoError(t, err)

			err = batch.GenerateAttrs()
			require.NoError(t, err)

			err = batch.GenerateSeqNumbers()
			require.NoError(t, err)

			err = batch.Validate()
			require.NoError(t, err)
		})
	}

}

func TestValidateAttrsRejectsMismatchedTotalAmount(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "ctr_batch.xml"))
	require.NoError(t, err)

	batch := NewReport()
	require.NoError(t, xml.Unmarshal(buf, &batch))
	require.NoError(t, batch.Validate())

	batch.TotalAmount = 0
	err = batch.Validate()
	require.Error(t, err)
	require.ErrorContains(t, err, "TotalAmount")
}

func TestGenerateAttrsFillsTotalAmountFromActivities(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "ctr_batch.xml"))
	require.NoError(t, err)

	batch := NewReport()
	require.NoError(t, xml.Unmarshal(buf, &batch))
	batch.TotalAmount = 0
	require.NoError(t, batch.GenerateAttrs())
	require.Equal(t, 47000.0, batch.TotalAmount)
	require.NoError(t, batch.Validate())
}

func TestValidateAttrsRejectsMismatchedPartyCount(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "ctr_batch.xml"))
	require.NoError(t, err)

	batch := NewReport()
	require.NoError(t, xml.Unmarshal(buf, &batch))
	batch.PartyCount = 99
	err = batch.Validate()
	require.Error(t, err)
	require.ErrorContains(t, err, "PartyCount")
}

func TestElements(t *testing.T) {

	t.Run("EFilingBatchXML", func(t *testing.T) {

		sample := EFilingBatchXML{}
		require.Equal(t, "The FormTypeCode has invalid value", sample.Validate().Error())

		sample.FormTypeCode = fincen.Report112
		require.Equal(t, "The Activity has invalid value", sample.Validate().Error())

		var emptyActivity fincen.ElementActivity = (*emptyElementActivity)(nil)
		sample.Activity = append(sample.Activity, emptyActivity)
		sample.ActivityCount = 1

		require.Nil(t, sample.Validate())

		sample.StatusCode = "A"
		require.Equal(t, "The EFilingSubmissionXML has invalid value", sample.Validate().Error())
	})
}

func TestGenerateSeqNumbers(t *testing.T) {
	report := NewReport(fincen.Report112)
	require.NotNil(t, report)

	act1 := currency_transaction.NewActivity()
	require.NotNil(t, act1)

	act1.ActivityAssociation = &currency_transaction.ActivityAssociationType{}
	act1.CurrencyTransactionActivity = &currency_transaction.CurrencyTransactionActivityType{}

	require.Nil(t, report.AppendActivity(act1))
	require.Equal(t, fincen.SeqNumber(0), act1.SeqNum)

	report.GenerateSeqNumbers()

	require.Equal(t, fincen.SeqNumber(1), act1.SeqNum)
	require.Equal(t, fincen.SeqNumber(2), act1.ActivityAssociation.SeqNum)
	require.Equal(t, fincen.SeqNumber(3), act1.CurrencyTransactionActivity.SeqNum)
}

func TestAcknowledgementMarshalRoundTrip(t *testing.T) {
	for _, form := range []string{"8300", "ctr", "doep", "fbar", "sar"} {
		t.Run(form, func(t *testing.T) {
			buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", form+"_acknowledgement.xml"))
			require.NoError(t, err)

			report, err := CreateReportWithBuffer(buf)
			require.NoError(t, err)
			require.NotNil(t, report.EFilingSubmissionXML)

			out, err := xml.Marshal(report)
			require.NoError(t, err)

			// The root element keeps SeqNum and StatusCode, and it does not get
			// the namespace prefix or the count attributes of a batch file.
			require.Contains(t, string(out), `<EFilingBatchXML SeqNum="1" StatusCode="A">`)
			require.NotContains(t, string(out), "TotalAmount")
			require.NotContains(t, string(out), "fc2:")

			again, err := CreateReportWithBuffer(out)
			require.NoError(t, err)
			require.Equal(t, report.SeqNum, again.SeqNum)
			require.Equal(t, report.StatusCode, again.StatusCode)
			require.Equal(t, report.EFilingSubmissionXML, again.EFilingSubmissionXML)
			require.NoError(t, again.Validate())
		})
	}
}

// TestCreateAcknowledgementFollowsDocs follows the steps in the
// "Create an acknowledgement" section of the docs.
func TestCreateAcknowledgementFollowsDocs(t *testing.T) {
	report := NewReport(fincen.ReportSubmission)
	report.EFilingSubmissionXML = &EFilingSubmissionXML{
		StatusCode: "A",
		EFilingActivityXML: []EFilingActivityXML{
			{BSAID: "31000000000001"},
			{BSAID: "31000000000002"},
		},
	}

	require.NoError(t, report.GenerateAttrs())

	// Without sequence numbers, the submission and the activities have the
	// sequence number 0, and Validate rejects the duplicates.
	require.Error(t, report.Validate())

	require.NoError(t, report.GenerateSeqNumbers())
	require.NoError(t, report.Validate())

	out, err := xml.Marshal(report)
	require.NoError(t, err)
	require.Contains(t, string(out), `<EFilingBatchXML StatusCode="A">`)
}
