// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package exempt_designation

import (
	"encoding/xml"
	"reflect"
	"testing"

	"github.com/moov-io/fincen"

	"github.com/stretchr/testify/require"
)

func mocParties() map[string][]byte {
	parties := make(map[string][]byte)

	parties[PartyTransmitter] = []byte(`<Party SeqNum="4">
	<ActivityPartyTypeCode>35</ActivityPartyTypeCode>
	<PartyName SeqNum="5">
		<PartyNameTypeCode>L</PartyNameTypeCode>
		<RawPartyFullName>Transmitter legal name</RawPartyFullName>
	</PartyName>
	<Address SeqNum="6">
		<RawCityText>Transmitter city</RawCityText>
		<RawCountryCodeText>US</RawCountryCodeText>
		<RawStateCodeText>VA</RawStateCodeText>
		<RawStreetAddress1Text>Transmitter street address</RawStreetAddress1Text>
		<RawZIPCode>22113</RawZIPCode>
	</Address>
	<PhoneNumber SeqNum="7">
		<PhoneNumberText>7217894455</PhoneNumberText>
	</PhoneNumber>
	<PartyIdentification SeqNum="8">
		<PartyIdentificationNumberText>458985215</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>2</PartyIdentificationTypeCode>
	</PartyIdentification>
</Party>`)

	parties[PartyTransmitterContact] = []byte(`<Party SeqNum="10">
	<ActivityPartyTypeCode>37</ActivityPartyTypeCode>
	<PartyName SeqNum="11">
		<PartyNameTypeCode>L</PartyNameTypeCode>
		<RawPartyFullName>Transmitter contact legal name</RawPartyFullName>
	</PartyName>
</Party>`)

	parties[PartyExemptParty] = []byte(`<Party SeqNum="10">
	<ActivityPartyTypeCode>11</ActivityPartyTypeCode>
	<PartyAsEntityOrganizationIndicator>Y</PartyAsEntityOrganizationIndicator>
	<PartyName SeqNum="24">
		<PartyNameTypeCode>L</PartyNameTypeCode>
		<RawEntityIndividualLastName>Johnson Wedding Company</RawEntityIndividualLastName>
	</PartyName>
	<PartyName SeqNum="25">
		<PartyNameTypeCode>DBA</PartyNameTypeCode>
		<RawPartyFullName>JWC</RawPartyFullName>
	</PartyName>
	<Address SeqNum="26">
		<RawCityText>Rockcreek</RawCityText>
		<RawStateCodeText>NY</RawStateCodeText>
		<RawStreetAddress1Text>987 Flint Street</RawStreetAddress1Text>
		<RawZIPCode>21121</RawZIPCode>
	</Address>
	<PhoneNumber SeqNum="27">
		<PhoneNumberExtensionText>4412</PhoneNumberExtensionText>
		<PhoneNumberText>3659855214</PhoneNumberText>
	</PhoneNumber>
	<PartyIdentification SeqNum="28">
		<PartyIdentificationNumberText>212121211</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>2</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyOccupationBusiness SeqNum="29">
		<NAICSCode>554</NAICSCode>
		<OccupationBusinessText>Wedding Planner</OccupationBusinessText>
	</PartyOccupationBusiness>
	<ElectronicAddress SeqNum="30">
		<ElectronicAddressText>johnson@wedding.org</ElectronicAddressText>
	</ElectronicAddress>
</Party>`)

	parties[PartyExemptFilerBank] = []byte(`<Party SeqNum="11">
	<ActivityPartyTypeCode>45</ActivityPartyTypeCode>
	<PrimaryRegulatorTypeCode>1</PrimaryRegulatorTypeCode>
	<PartyName SeqNum="31">
		<RawPartyFullName>Bank of the West</RawPartyFullName>
	</PartyName>
	<Address SeqNum="32">
		<RawCityText>Cityville</RawCityText>
		<RawStateCodeText>AZ</RawStateCodeText>
		<RawStreetAddress1Text>555 Rolling Creek Way</RawStreetAddress1Text>
		<RawZIPCode>554478985</RawZIPCode>
	</Address>
	<PartyIdentification SeqNum="33">
		<PartyIdentificationNumberText>318181818</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>2</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyIdentification SeqNum="34">
		<PartyIdentificationNumberText>445581258</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>14</PartyIdentificationTypeCode>
	</PartyIdentification>
</Party>`)

	parties[PartyExemptAffiliatedBank] = []byte(`<Party SeqNum="11">
	<ActivityPartyTypeCode>12</ActivityPartyTypeCode>
	<PrimaryRegulatorTypeCode>1</PrimaryRegulatorTypeCode>
	<PartyName SeqNum="31">
		<RawPartyFullName>West Down Station Bank</RawPartyFullName>
	</PartyName>
	<Address SeqNum="32">
		<RawCityText>Cityville</RawCityText>
		<RawStateCodeText>AZ</RawStateCodeText>
		<RawStreetAddress1Text>19 Rolling Meadows Avenue</RawStreetAddress1Text>
		<RawZIPCode>44578</RawZIPCode>
	</Address>
	<PartyIdentification SeqNum="33">
		<PartyIdentificationNumberText>665523259</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>2</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyIdentification SeqNum="34">
		<PartyIdentificationNumberText>332211454</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>14</PartyIdentificationTypeCode>
	</PartyIdentification>
</Party>`)

	parties[PartyAuthorizedOfficial] = []byte(`<Party SeqNum="88">
	<ActivityPartyTypeCode>3</ActivityPartyTypeCode>
	<PartyName SeqNum="89">
		<RawIndividualTitleText>Authorizing person title</RawIndividualTitleText>
		<RawPartyFullName>Authorizing person name</RawPartyFullName>
	</PartyName>
</Party>`)

	return parties
}

func TestParty(t *testing.T) {
	t.Run("Transmitter", func(t *testing.T) {
		sample := mocParties()[PartyTransmitter]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)

		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(4))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyTransmitter))
		require.Equal(t, len(party.PartyName), 1)
		require.NotNil(t, party.Address)
		require.NotNil(t, party.PhoneNumber)
		require.Equal(t, len(party.PartyIdentification), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(5))
		require.Equal(t, *name.PartyNameTypeCode, ValidatePartyNameCodeType(fincen.IndicateLegalName))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Transmitter legal name"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(6))
		require.Equal(t, address.RawCityText, fincen.RestrictString50("Transmitter city"))
		require.Equal(t, *address.RawCountryCodeText, fincen.RestrictString2("US"))
		require.Equal(t, address.RawStateCodeText, fincen.RestrictString3("VA"))
		require.Equal(t, address.RawStreetAddress1Text, fincen.RestrictString100("Transmitter street address"))
		require.Equal(t, address.RawZIPCode, fincen.RestrictString9("22113"))

		number := party.PhoneNumber
		require.Equal(t, number.SeqNum, fincen.SeqNumber(7))
		require.Equal(t, *number.PhoneNumberText, fincen.RestrictString16("7217894455"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(8))
		require.Equal(t, identification.PartyIdentificationNumberText, fincen.RestrictString25("458985215"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("2"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Transmitter Contact", func(t *testing.T) {
		sample := mocParties()[PartyTransmitterContact]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)

		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(10))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyTransmitterContact))
		require.Equal(t, len(party.PartyName), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(11))
		require.Equal(t, *name.PartyNameTypeCode, ValidatePartyNameCodeType(fincen.IndicateLegalName))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Transmitter contact legal name"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Exempt Party", func(t *testing.T) {
		sample := mocParties()[PartyExemptParty]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)

		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(10))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyExemptParty))
		require.Equal(t, len(party.PartyName), 2)
		require.NotNil(t, party.Address)
		require.NotNil(t, party.PhoneNumber)
		require.NotNil(t, party.ElectronicAddress)
		require.Equal(t, len(party.PartyIdentification), 1)
		require.Equal(t, *party.PartyAsEntityOrganizationIndicator, fincen.ValidateIndicatorNullType("Y"))

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(24))
		require.Equal(t, *name.PartyNameTypeCode, ValidatePartyNameCodeType(fincen.IndicateLegalName))
		require.Equal(t, *name.RawEntityIndividualLastName, fincen.RestrictString150("Johnson Wedding Company"))

		name = party.PartyName[1]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(25))
		require.Equal(t, *name.PartyNameTypeCode, ValidatePartyNameCodeType(fincen.IndicateDoingBusiness))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("JWC"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(26))
		require.Equal(t, address.RawCityText, fincen.RestrictString50("Rockcreek"))
		require.Equal(t, address.RawStateCodeText, fincen.RestrictString3("NY"))
		require.Equal(t, address.RawStreetAddress1Text, fincen.RestrictString100("987 Flint Street"))
		require.Equal(t, address.RawZIPCode, fincen.RestrictString9("21121"))

		number := party.PhoneNumber
		require.Equal(t, number.SeqNum, fincen.SeqNumber(27))
		require.Equal(t, *number.PhoneNumberExtensionText, fincen.RestrictString6("4412"))
		require.Equal(t, *number.PhoneNumberText, fincen.RestrictString16("3659855214"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(28))
		require.Equal(t, identification.PartyIdentificationNumberText, fincen.RestrictString25("212121211"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("2"))

		occ := party.PartyOccupationBusiness
		require.Equal(t, occ.SeqNum, fincen.SeqNumber(29))
		require.Equal(t, *occ.NAICSCode, fincen.RestrictString6("554"))
		require.Equal(t, *occ.OccupationBusinessText, fincen.RestrictString30("Wedding Planner"))

		eAddress := party.ElectronicAddress
		require.Equal(t, eAddress.SeqNum, fincen.SeqNumber(30))
		require.Equal(t, eAddress.ElectronicAddressText, fincen.RestrictString100("johnson@wedding.org"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Exempt Filer Bank", func(t *testing.T) {
		sample := mocParties()[PartyExemptFilerBank]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)

		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(11))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyExemptFilerBank))
		require.Equal(t, *party.PrimaryRegulatorTypeCode, ValidateFederalRegulatorCodeType("1"))
		require.Equal(t, len(party.PartyName), 1)
		require.NotNil(t, party.Address)
		require.Equal(t, len(party.PartyIdentification), 2)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(31))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Bank of the West"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(32))
		require.Equal(t, address.RawCityText, fincen.RestrictString50("Cityville"))
		require.Equal(t, address.RawStateCodeText, fincen.RestrictString3("AZ"))
		require.Equal(t, address.RawStreetAddress1Text, fincen.RestrictString100("555 Rolling Creek Way"))
		require.Equal(t, address.RawZIPCode, fincen.RestrictString9("554478985"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(33))
		require.Equal(t, identification.PartyIdentificationNumberText, fincen.RestrictString25("318181818"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("2"))

		identification = party.PartyIdentification[1]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(34))
		require.Equal(t, identification.PartyIdentificationNumberText, fincen.RestrictString25("445581258"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("14"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Exempt Affiliated Bank", func(t *testing.T) {
		sample := mocParties()[PartyExemptAffiliatedBank]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)

		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(11))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyExemptAffiliatedBank))
		require.Equal(t, *party.PrimaryRegulatorTypeCode, ValidateFederalRegulatorCodeType("1"))
		require.Equal(t, len(party.PartyName), 1)
		require.NotNil(t, party.Address)
		require.Equal(t, len(party.PartyIdentification), 2)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(31))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("West Down Station Bank"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(32))
		require.Equal(t, address.RawCityText, fincen.RestrictString50("Cityville"))
		require.Equal(t, address.RawStateCodeText, fincen.RestrictString3("AZ"))
		require.Equal(t, address.RawStreetAddress1Text, fincen.RestrictString100("19 Rolling Meadows Avenue"))
		require.Equal(t, address.RawZIPCode, fincen.RestrictString9("44578"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(33))
		require.Equal(t, identification.PartyIdentificationNumberText, fincen.RestrictString25("665523259"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("2"))

		identification = party.PartyIdentification[1]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(34))
		require.Equal(t, identification.PartyIdentificationNumberText, fincen.RestrictString25("332211454"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("14"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Authorized Official", func(t *testing.T) {
		sample := mocParties()["3"]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)

		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(88))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyAuthorizedOfficial))
		require.Equal(t, len(party.PartyName), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(89))
		require.Equal(t, *name.RawIndividualTitleText, fincen.RestrictString35("Authorizing person title"))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Authorizing person name"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})
}

func TestElements(t *testing.T) {

	t.Run("ActivityType", func(t *testing.T) {
		activity := NewActivity()

		require.Equal(t, "DOEPX", activity.FormTypeCode())
		require.Equal(t, "The Party has invalid min & max range", activity.Validate().Error())

		for i := 0; i < 6; i++ {
			activity.Party = append(activity.Party, &PartyType{})
		}
		activity.ActivityAssociation = &ActivityAssociationType{}
		activity.DesignationExemptActivity = &DesignationExemptActivityType{}

		require.Equal(t, "The Party type(transmitter) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyTransmitter})
		require.Equal(t, "The Party type(transmitter contact) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyTransmitterContact})
		require.Equal(t, "The Party type(exempt party) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyExemptParty})
		require.Equal(t, "The Party type(exempt filer bank) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyExemptFilerBank})
		require.Equal(t, "The DateYYYYMMDDType has invalid value", activity.Validate().Error())
	})

	t.Run("ActivityAssociationType", func(t *testing.T) {
		var sample ActivityAssociationType

		require.Equal(t, "The ActivityAssociation has invalid value", sample.Validate().Error())

		indicator := fincen.ValidateIndicatorNullType("Y")

		sample.ExemptionAmendedIndicator = &indicator
		sample.ExemptionRevokedIndicator = &indicator
		sample.InitialDesignationIndicator = &indicator
		require.Equal(t, "The ActivityAssociation has invalid value", sample.Validate().Error())
	})

	t.Run("PartyType", func(t *testing.T) {
		var sample PartyType

		require.Equal(t, "The ActivityPartyCode has invalid value", sample.Validate().Error())

		sample = PartyType{ActivityPartyTypeCode: PartyTransmitter}

		require.Equal(t, "The PartyName is a required field", sample.Validate().Error())
		sample.PartyName = append(sample.PartyName, &PartyNameType{})
		require.Equal(t, "The Address is a required field", sample.Validate().Error())
		sample.Address = &AddressType{}
		require.Equal(t, "The PhoneNumber is a required field", sample.Validate().Error())
		sample.PhoneNumber = &PhoneNumberType{}
		require.Equal(t, "The PartyIdentification is a required field", sample.Validate().Error())

		sample = PartyType{ActivityPartyTypeCode: PartyTransmitterContact}

		require.Equal(t, "The PartyName is a required field", sample.Validate().Error())

		sample = PartyType{ActivityPartyTypeCode: PartyExemptParty}

		sample.PartyName = nil
		require.Equal(t, "The PartyName has invalid min & max range", sample.Validate().Error())
		sample.PartyName = append(sample.PartyName, &PartyNameType{})
		require.Equal(t, "The Address is a required field", sample.Validate().Error())
		sample.Address = &AddressType{}
		require.Equal(t, "The PartyIdentification is a required field", sample.Validate().Error())

		sample = PartyType{ActivityPartyTypeCode: PartyExemptFilerBank}

		require.Equal(t, "The PartyName is a required field", sample.Validate().Error())
		sample.PartyName = append(sample.PartyName, &PartyNameType{})
		require.Equal(t, "The PrimaryRegulatorTypeCode is a required field", sample.Validate().Error())
		rType := ValidateFederalRegulatorCodeType("1")
		sample.PrimaryRegulatorTypeCode = &rType
		require.Equal(t, "The Address is a required field", sample.Validate().Error())
		sample.Address = &AddressType{}
		require.Equal(t, "The PartyIdentification has invalid min & max range", sample.Validate().Error())
	})

	t.Run("PartyNameType", func(t *testing.T) {
		var sample PartyNameType

		require.NoError(t, sample.Validate())
		require.NoError(t, sample.Validate("INVALID"))
		require.Equal(t, "The PartyNameTypeCode is a required field", sample.Validate(PartyTransmitter).Error())

		nameType := ValidatePartyNameCodeType("")
		sample.PartyNameTypeCode = &nameType
		require.Equal(t, "The PartyNameCode has invalid value (ValidatePartyNameCodeType)", sample.Validate(PartyTransmitter).Error())
		nameType = fincen.IndicateLegalName
		require.Equal(t, "The RawPartyFullName is a required field", sample.Validate(PartyTransmitter).Error())

		require.Equal(t, "The RawEntityIndividualLastName is a required field", sample.Validate(PartyExemptParty).Error())
		nameType = fincen.IndicateDoingBusiness
		require.Equal(t, "The RawPartyFullName is a required field", sample.Validate(PartyExemptParty).Error())
		sample.PartyNameTypeCode = nil
		require.Equal(t, "The PartyNameTypeCode is a required field", sample.Validate(PartyExemptParty).Error())

		require.Equal(t, "The RawPartyFullName is a required field", sample.Validate(PartyExemptFilerBank).Error())
	})

	t.Run("AddressType", func(t *testing.T) {
		var sample AddressType

		require.NoError(t, sample.Validate())
		require.NoError(t, sample.Validate(PartyExemptParty))
		require.Equal(t, "The RawCountryCodeText is a required field", sample.Validate(PartyTransmitter).Error())
		require.Equal(t, "The Address should be omitted", sample.Validate("INVALID").Error())

	})

	t.Run("ElectronicAddressType", func(t *testing.T) {
		var sample ElectronicAddressType

		require.NoError(t, sample.Validate())
		require.NoError(t, sample.Validate(PartyExemptParty))
		require.Equal(t, "The ElectronicAddress should be omitted", sample.Validate("INVALID").Error())

	})

	t.Run("PartyIdentificationType", func(t *testing.T) {
		var sample PartyIdentificationType

		require.Equal(t, "The PartyIdentificationCode has invalid value", sample.Validate().Error())
		require.Equal(t, "The PartyIdentificationCode has invalid value", sample.Validate(PartyExemptParty).Error())
		require.Equal(t, "The PartyIdentification should be omitted", sample.Validate("INVALID").Error())

	})

	t.Run("PartyOccupationBusinessType", func(t *testing.T) {
		var sample PartyOccupationBusinessType

		require.NoError(t, sample.Validate())
		require.NoError(t, sample.Validate(PartyExemptParty))
		require.Equal(t, "The PartyOccupationBusiness should be omitted", sample.Validate("INVALID").Error())

	})

	t.Run("PhoneNumberType", func(t *testing.T) {
		var sample PhoneNumberType

		require.NoError(t, sample.Validate())
		require.Equal(t, "The PhoneNumber should be omitted", sample.Validate("INVALID").Error())
		require.Equal(t, "The PhoneNumberText is a required field", sample.Validate(PartyTransmitter).Error())
		require.Equal(t, "The PhoneNumberText is a required field", sample.Validate(PartyExemptParty).Error())
		require.Equal(t, "The PhoneNumberText is a required field", sample.Validate(PartyAuthorizedOfficial).Error())

	})

}

// TestPartyTypeRulesRun checks that Party.Validate sends the party type code to the
// child elements, so the party-type rules of the child elements run.
func TestPartyTypeRulesRun(t *testing.T) {
	load := func(t *testing.T, code string) PartyType {
		var party PartyType
		require.NoError(t, xml.Unmarshal(mocParties()[code], &party))
		require.NoError(t, party.Validate())
		return party
	}

	t.Run("exempt party legal name in last name, with DBA name", func(t *testing.T) {
		party := load(t, PartyExemptParty)
		require.NotNil(t, party.PartyName[0].RawEntityIndividualLastName)
	})

	t.Run("exempt party legal name without last name", func(t *testing.T) {
		party := load(t, PartyExemptParty)
		party.PartyName[0].RawEntityIndividualLastName = nil
		require.ErrorContains(t, party.Validate(), "RawEntityIndividualLastName is a required field (PartyNameType)")
	})

	t.Run("transmitter phone without PhoneNumberText", func(t *testing.T) {
		party := load(t, PartyTransmitter)
		party.PhoneNumber.PhoneNumberText = nil
		require.ErrorContains(t, party.Validate(), "PhoneNumberText is a required field (PhoneNumberType)")
	})

	t.Run("transmitter address without RawCountryCodeText", func(t *testing.T) {
		party := load(t, PartyTransmitter)
		party.Address.RawCountryCodeText = nil
		require.ErrorContains(t, party.Validate(), "RawCountryCodeText is a required field (AddressType)")
	})
}
