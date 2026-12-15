// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package batch

import (
	"encoding/xml"
	"os"
	"path"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/schema"
	"github.com/moov-io/fincen/pkg/suspicious_activity"
	"github.com/stretchr/testify/require"
)

// A closed subject account (FinCEN SAR Item 27e) is written with
// <AccountClosedIndicator> before <PartyAccountAssociationTypeCode>,
// as the SARX batch schema requires.
func TestSARXAccountClosedPassesOfficialSchema(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "sar_batch.xml"))
	require.NoError(t, err)

	r, err := CreateReportWithBuffer(buf)
	require.NoError(t, err)
	require.Len(t, r.Activity, 1)

	activity, ok := r.Activity[0].(*suspicious_activity.ActivityType)
	require.True(t, ok)

	var institution *suspicious_activity.AccountAssociationParty
	for _, party := range activity.Party {
		if party.ActivityPartyTypeCode == suspicious_activity.PartySubject && party.PartyAccountAssociation != nil {
			institution = party.PartyAccountAssociation.Party[0]
		}
	}
	require.NotNil(t, institution)

	institution.Account = append(institution.Account, &suspicious_activity.AccountType{
		SeqNum:            76,
		AccountNumberText: fincen.Ptr(fincen.RestrictString40("1502417873")),
		PartyAccountAssociation: suspicious_activity.PartyAccountAssociationType{
			SeqNum:                          77,
			AccountClosedIndicator:          fincen.Ptr(fincen.ValidateIndicatorNullType("Y")),
			PartyAccountAssociationTypeCode: "5",
		},
	})
	require.NoError(t, r.GenerateAttrs())
	require.NoError(t, r.Validate())

	out, err := xml.MarshalIndent(r, "", "  ")
	require.NoError(t, err)
	require.NoError(t, schema.ValidateForm(fincen.Report111, out))
}
