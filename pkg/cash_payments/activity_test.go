package cash_payments

import (
	"encoding/xml"
	"reflect"
	"testing"

	"github.com/moov-io/fincen"

	"github.com/stretchr/testify/require"
)

func mocParties() map[string][]byte {
	parties := make(map[string][]byte)

	parties[PartyTransmitter] = []byte(`<Party SeqNum="3">
	<ActivityPartyTypeCode>35</ActivityPartyTypeCode>
	<PartyName SeqNum="4">
		<PartyNameTypeCode>L</PartyNameTypeCode>
		<RawPartyFullName>Transmitter Legal Name</RawPartyFullName>
	</PartyName>
	<Address SeqNum="5">
		<RawCityText>McLean</RawCityText>
		<RawCountryCodeText>US</RawCountryCodeText>
		<RawStateCodeText>VA</RawStateCodeText>
		<RawStreetAddress1Text>123 Street</RawStreetAddress1Text>
		<RawZIPCode>55478</RawZIPCode>
	</Address>
	<PhoneNumber SeqNum="6">
		<PhoneNumberText>7031231234</PhoneNumberText>
	</PhoneNumber>
	<PartyIdentification SeqNum="7">
		<PartyIdentificationNumberText>451898562</PartyIdentificationNumberText>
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

	parties[PartyIndividual] = []byte(`<Party SeqNum="95">
	<ActivityPartyTypeCode>16</ActivityPartyTypeCode>
	<IndividualBirthDateText>19750101</IndividualBirthDateText>
	<PartyName SeqNum="96">
		<RawEntityIndividualLastName>Williams</RawEntityIndividualLastName>
		<RawIndividualFirstName>John</RawIndividualFirstName>
		<RawIndividualMiddleName>Holmes</RawIndividualMiddleName>
	</PartyName>
	<Address SeqNum="97">
		<RawCityText>Rockville</RawCityText>
		<RawCountryCodeText>US</RawCountryCodeText>
		<RawStateCodeText>MD</RawStateCodeText>
		<RawStreetAddress1Text>456 Street</RawStreetAddress1Text>
		<RawZIPCode>254789841</RawZIPCode>
	</Address>
	<PartyIdentification SeqNum="98">
		<PartyIdentificationNumberText>125489563</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>1</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyIdentification SeqNum="99">
		<OtherIssuerStateText>FL</OtherIssuerStateText>
		<PartyIdentificationNumberText>G459851234</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>5</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyOccupationBusiness SeqNum="100">
		<OccupationBusinessText>Business description</OccupationBusinessText>
	</PartyOccupationBusiness>
</Party>`)

	parties[PartyPerson] = []byte(`<Party SeqNum="253">
	<ActivityPartyTypeCode>23</ActivityPartyTypeCode>
	<PartyTypeCode>O</PartyTypeCode>
	<PartyName SeqNum="254">
		<PartyNameTypeCode>L</PartyNameTypeCode>
		<RawEntityIndividualLastName>Bob&#39;s Business</RawEntityIndividualLastName>
	</PartyName>
	<PartyName SeqNum="255">
		<PartyNameTypeCode>DBA</PartyNameTypeCode>
		<RawPartyFullName>Bobby&#39;s Business</RawPartyFullName>
	</PartyName>
	<Address SeqNum="256">
		<RawCityText>Silver Spring</RawCityText>
		<RawCountryCodeText>US</RawCountryCodeText>
		<RawStateCodeText>MD</RawStateCodeText>
		<RawStreetAddress1Text>789 Street</RawStreetAddress1Text>
		<RawZIPCode>54789</RawZIPCode>
	</Address>
	<PartyIdentification SeqNum="257">
		<PartyIdentificationNumberText>565898523</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>1</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyIdentification SeqNum="258">
		<PartyIdentificationNumberText>554123985</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>2</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyIdentification SeqNum="259">
		<OtherIssuerStateText>CA</OtherIssuerStateText>
		<PartyIdentificationNumberText>5326547</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>999</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyOccupationBusiness SeqNum="260">
		<OccupationBusinessText>Business description</OccupationBusinessText>
	</PartyOccupationBusiness>
</Party>`)

	parties[PartyBusiness] = []byte(`<Party SeqNum="36">
	<ActivityPartyTypeCode>4</ActivityPartyTypeCode>
	<PartyName SeqNum="37">
		<RawPartyFullName>Name of business that received cash</RawPartyFullName>
	</PartyName>
	<Address SeqNum="38">
		<RawCityText>Richmond</RawCityText>
		<RawStateCodeText>VA</RawStateCodeText>
		<RawStreetAddress1Text>159 Street</RawStreetAddress1Text>
		<RawZIPCode>66589</RawZIPCode>
	</Address>
	<PartyIdentification SeqNum="39">
		<PartyIdentificationNumberText>565898523</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>2</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyIdentification SeqNum="40">
		<PartyIdentificationNumberText>554123985</PartyIdentificationNumberText>
		<PartyIdentificationTypeCode>1</PartyIdentificationTypeCode>
	</PartyIdentification>
	<PartyOccupationBusiness SeqNum="41">
		<OccupationBusinessText>Business description</OccupationBusinessText>
	</PartyOccupationBusiness>
</Party>`)

	parties[PartyAuthorizedOfficial] = []byte(`<Party SeqNum="88">
	<ActivityPartyTypeCode>3</ActivityPartyTypeCode>
	<PartyName SeqNum="89">
		<RawIndividualTitleText>Authorizing person title</RawIndividualTitleText>
	</PartyName>
</Party>`)

	parties[PartyContactAssistance] = []byte(`<Party SeqNum="174">
	<ActivityPartyTypeCode>8</ActivityPartyTypeCode>
	<PartyName SeqNum="175">
		<RawPartyFullName>Contact name</RawPartyFullName>
	</PartyName>
	<PhoneNumber SeqNum="176">
		<PhoneNumberText>4589774512</PhoneNumberText>
	</PhoneNumber>
</Party>`)

	return parties
}

func TestParty(t *testing.T) {
	t.Run("Transmitter", func(t *testing.T) {
		sample := mocParties()[PartyTransmitter]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)
		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(3))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyTransmitter))
		require.Equal(t, len(party.PartyName), 1)
		require.Equal(t, len(party.PartyIdentification), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(4))
		require.Equal(t, *name.PartyNameTypeCode, ValidatePartyNameCodeType(fincen.IndicateLegalName))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Transmitter Legal Name"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(5))
		require.Equal(t, *address.RawCityText, fincen.RestrictString50("McLean"))
		require.Equal(t, *address.RawCountryCodeText, fincen.RestrictString2("US"))
		require.Equal(t, *address.RawStateCodeText, fincen.RestrictString3("VA"))
		require.Equal(t, *address.RawStreetAddress1Text, fincen.RestrictString100("123 Street"))
		require.Equal(t, *address.RawZIPCode, fincen.RestrictString9("55478"))

		number := party.PhoneNumber
		require.Equal(t, number.SeqNum, fincen.SeqNumber(6))
		require.Equal(t, *number.PhoneNumberText, fincen.RestrictString16("7031231234"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(7))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("451898562"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("2"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Transmitter contact", func(t *testing.T) {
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

	t.Run("Individual from whom the cash was received", func(t *testing.T) {
		sample := mocParties()[PartyIndividual]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)
		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(95))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyIndividual))
		require.Equal(t, *party.IndividualBirthDateText, fincen.DateYYYYMMDDOrBlankType("19750101"))
		require.Equal(t, len(party.PartyName), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(96))
		require.Equal(t, *name.RawEntityIndividualLastName, fincen.RestrictString150("Williams"))
		require.Equal(t, *name.RawIndividualFirstName, fincen.RestrictString35("John"))
		require.Equal(t, *name.RawIndividualMiddleName, fincen.RestrictString35("Holmes"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(97))
		require.Equal(t, *address.RawCityText, fincen.RestrictString50("Rockville"))
		require.Equal(t, *address.RawCountryCodeText, fincen.RestrictString2("US"))
		require.Equal(t, *address.RawStateCodeText, fincen.RestrictString3("MD"))
		require.Equal(t, *address.RawStreetAddress1Text, fincen.RestrictString100("456 Street"))
		require.Equal(t, *address.RawZIPCode, fincen.RestrictString9("254789841"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(98))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("125489563"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("1"))

		identification = party.PartyIdentification[1]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(99))
		require.Equal(t, *identification.OtherIssuerStateText, fincen.RestrictString3("FL"))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("G459851234"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("5"))

		business := party.PartyOccupationBusiness
		require.Equal(t, business.SeqNum, fincen.SeqNumber(100))
		require.Equal(t, business.OccupationBusinessText, fincen.RestrictString30("Business description"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Person on whose behalf transaction conducted", func(t *testing.T) {
		sample := mocParties()[PartyPerson]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)
		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(253))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyPerson))
		require.Equal(t, *party.PartyTypeCode, fincen.ValidatePartyTypeCode("O"))
		require.Equal(t, len(party.PartyName), 2)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(254))
		require.Equal(t, *name.PartyNameTypeCode, ValidatePartyNameCodeType(fincen.IndicateLegalName))
		require.Equal(t, *name.RawEntityIndividualLastName, fincen.RestrictString150("Bob's Business"))

		name = party.PartyName[1]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(255))
		require.Equal(t, *name.PartyNameTypeCode, ValidatePartyNameCodeType(fincen.IndicateDoingBusiness))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Bobby's Business"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(256))
		require.Equal(t, *address.RawCityText, fincen.RestrictString50("Silver Spring"))
		require.Equal(t, *address.RawCountryCodeText, fincen.RestrictString2("US"))
		require.Equal(t, *address.RawStateCodeText, fincen.RestrictString3("MD"))
		require.Equal(t, *address.RawStreetAddress1Text, fincen.RestrictString100("789 Street"))
		require.Equal(t, *address.RawZIPCode, fincen.RestrictString9("54789"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(257))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("565898523"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("1"))

		identification = party.PartyIdentification[1]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(258))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("554123985"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("2"))

		identification = party.PartyIdentification[2]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(259))
		require.Equal(t, *identification.OtherIssuerStateText, fincen.RestrictString3("CA"))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("5326547"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("999"))

		business := party.PartyOccupationBusiness
		require.Equal(t, business.SeqNum, fincen.SeqNumber(260))
		require.Equal(t, business.OccupationBusinessText, fincen.RestrictString30("Business description"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Business that received cash", func(t *testing.T) {
		sample := mocParties()[PartyBusiness]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)
		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(36))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyBusiness))
		require.Equal(t, len(party.PartyName), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(37))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Name of business that received cash"))

		address := party.Address
		require.Equal(t, address.SeqNum, fincen.SeqNumber(38))
		require.Equal(t, *address.RawCityText, fincen.RestrictString50("Richmond"))
		require.Equal(t, *address.RawStateCodeText, fincen.RestrictString3("VA"))
		require.Equal(t, *address.RawStreetAddress1Text, fincen.RestrictString100("159 Street"))
		require.Equal(t, *address.RawZIPCode, fincen.RestrictString9("66589"))

		identification := party.PartyIdentification[0]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(39))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("565898523"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("2"))

		identification = party.PartyIdentification[1]
		require.Equal(t, identification.SeqNum, fincen.SeqNumber(40))
		require.Equal(t, *identification.PartyIdentificationNumberText, fincen.RestrictString25("554123985"))
		require.Equal(t, identification.PartyIdentificationTypeCode, ValidatePartyIdentificationCodeType("1"))

		business := party.PartyOccupationBusiness
		require.Equal(t, business.SeqNum, fincen.SeqNumber(41))
		require.Equal(t, business.OccupationBusinessText, fincen.RestrictString30("Business description"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Authorized official", func(t *testing.T) {
		sample := mocParties()[PartyAuthorizedOfficial]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)
		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(88))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyAuthorizedOfficial))
		require.Equal(t, len(party.PartyName), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(89))
		require.Equal(t, *name.RawIndividualTitleText, fincen.RestrictString35("Authorizing person title"))

		buf, err := xml.MarshalIndent(&party, "", "\t")
		require.NoError(t, err)
		require.Equal(t, reflect.DeepEqual(sample, buf), true)

		err = party.Validate()
		require.NoError(t, err)
	})

	t.Run("Contact for assistance", func(t *testing.T) {
		sample := mocParties()[PartyContactAssistance]
		party := PartyType{}
		err := xml.Unmarshal(sample, &party)
		require.NoError(t, err)

		require.Equal(t, party.SeqNum, fincen.SeqNumber(174))
		require.Equal(t, party.ActivityPartyTypeCode, ValidateActivityPartyCodeType(PartyContactAssistance))
		require.Equal(t, len(party.PartyName), 1)

		name := party.PartyName[0]
		require.Equal(t, name.SeqNum, fincen.SeqNumber(175))
		require.Equal(t, *name.RawPartyFullName, fincen.RestrictString150("Contact name"))

		number := party.PhoneNumber
		require.Equal(t, number.SeqNum, fincen.SeqNumber(176))
		require.Equal(t, *number.PhoneNumberText, fincen.RestrictString16("4589774512"))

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

		require.Equal(t, "8300X", activity.FormTypeCode())
		require.Equal(t, "The Party has invalid min & max range", activity.Validate().Error())

		for i := 0; i < 4; i++ {
			activity.Party = append(activity.Party, &PartyType{})
		}
		activity.CurrencyTransactionActivity = &CurrencyTransactionActivityType{}

		require.Equal(t, "The Party type(transmitter) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyTransmitter})
		require.Equal(t, "The Party type(transmitter contact) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyTransmitterContact})
		require.Equal(t, "The Party type(authorized official) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyAuthorizedOfficial})
		require.Equal(t, "The Party type(business that received cash) is a required field", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyBusiness})
		require.Equal(t, "The DateYYYYMMDDType has invalid value", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyBusiness})
		require.Equal(t, "The Party type(business that received cash) has invalid min & max range", activity.Validate().Error())

		activity.Party = append(activity.Party, &PartyType{ActivityPartyTypeCode: PartyAuthorizedOfficial})
		require.Equal(t, "The Party type(authorized official) has invalid min & max range", activity.Validate().Error())

	})

	t.Run("PartyType", func(t *testing.T) {
		var sample PartyType

		require.Equal(t, "The ActivityPartyCode has invalid value", sample.Validate().Error())

		sample.ActivityPartyTypeCode = PartyTransmitter
		require.Equal(t, "The PartyName is a required field", sample.Validate().Error())

		sample.PartyName = append(sample.PartyName, &PartyNameType{})
		require.Equal(t, "The Address is a required field", sample.Validate().Error())

		sample.Address = &AddressType{}
		require.Equal(t, "The PhoneNumber is a required field", sample.Validate().Error())

		sample.PhoneNumber = &PhoneNumberType{}
		require.Equal(t, "The PartyIdentification is a required field", sample.Validate().Error())

		for i := 0; i < 5; i++ {
			sample.PartyIdentification = append(sample.PartyIdentification, &PartyIdentificationType{})
		}
		require.Equal(t, "The PartyIdentification has invalid min & max range", sample.Validate().Error())

		sample.ActivityPartyTypeCode = PartyTransmitterContact
		sample.PartyName = nil
		require.Equal(t, "The PartyName is a required field", sample.Validate().Error())

		sample.ActivityPartyTypeCode = PartyIndividual
		require.Equal(t, "The PartyName is a required field", sample.Validate().Error())

		sample.PartyName = append(sample.PartyName, &PartyNameType{})
		require.Equal(t, "The PartyIdentification has invalid min & max range", sample.Validate().Error())

		for i := 0; i < 5; i++ {
			sample.PartyIdentification = append(sample.PartyIdentification, &PartyIdentificationType{})
		}
		require.Equal(t, "The PartyIdentification has invalid min & max range", sample.Validate().Error())

		sample.ActivityPartyTypeCode = PartyPerson
		sample.PartyName = nil
		require.Equal(t, "The PartyTypeCode is a required field", sample.Validate().Error())

		pType := fincen.ValidatePartyTypeCode("I")
		sample.PartyTypeCode = &pType
		for i := 0; i < 5; i++ {
			sample.PartyName = append(sample.PartyName, &PartyNameType{})
		}
		require.Equal(t, "The PartyName has invalid min & max range", sample.Validate().Error())

		sample.ActivityPartyTypeCode = PartyBusiness
		sample.PartyIdentification = nil
		require.Equal(t, "The PartyIdentification is a required field", sample.Validate().Error())

		sample.PartyName = nil
		require.Equal(t, "The PartyName is a required field", sample.Validate().Error())

	})

	t.Run("PartyNameType", func(t *testing.T) {
		var sample PartyNameType

		require.NoError(t, sample.Validate())
		require.NoError(t, sample.Validate("INVALID"))
		require.Equal(t, "The RawPartyFullName is a required field", sample.Validate(PartyBusiness).Error())
		require.Equal(t, "The RawIndividualTitleText is a required field", sample.Validate(PartyAuthorizedOfficial).Error())
		require.Equal(t, "The RawPartyFullName is a required field", sample.Validate(PartyContactAssistance).Error())
		require.Equal(t, "The PartyNameTypeCode has invalid value", sample.Validate(PartyTransmitter).Error())

		c := ValidatePartyNameCodeType(fincen.IndicateLegalName)
		sample.PartyNameTypeCode = &c
		// The legal name of the person on whose behalf the transaction was conducted
		// is recorded in RawEntityIndividualLastName, so RawPartyFullName is not required.
		require.NoError(t, sample.Validate(PartyPerson))
		dba := ValidatePartyNameCodeType(fincen.IndicateDoingBusiness)
		sample.PartyNameTypeCode = &dba
		require.NoError(t, sample.Validate(PartyPerson))
		sample.PartyNameTypeCode = &c
		require.Equal(t, "The RawPartyFullName is a required field", sample.Validate(PartyTransmitterContact).Error())

	})

	t.Run("AddressType", func(t *testing.T) {
		var sample AddressType

		require.NoError(t, sample.Validate())
		require.NoError(t, sample.Validate("INVALID"))
		require.Equal(t, "The RawCityText is a required field", sample.Validate(PartyTransmitter).Error())

		v50 := fincen.RestrictString50("SAMPLE")
		sample.RawCityText = &v50
		require.Equal(t, "The RawCountryCodeText is a required field", sample.Validate(PartyTransmitter).Error())

		v2 := fincen.RestrictString2("US")
		sample.RawCountryCodeText = &v2
		require.Equal(t, "The RawStateCodeText is a required field", sample.Validate(PartyTransmitter).Error())

		// An address in a country other than US, CA, MX or a U.S. Territory has no state.
		fr := fincen.RestrictString2("FR")
		sample.RawCountryCodeText = &fr
		require.Equal(t, "The RawStreetAddress1Text is a required field", sample.Validate(PartyTransmitter).Error())
		sample.RawCountryCodeText = &v2

		v3 := fincen.RestrictString3("SA")
		sample.RawStateCodeText = &v3
		require.Equal(t, "The RawStreetAddress1Text is a required field", sample.Validate(PartyTransmitter).Error())

		v100 := fincen.RestrictString100("SA")
		sample.RawStreetAddress1Text = &v100
		require.Equal(t, "The RawZIPCode is a required field", sample.Validate(PartyTransmitter).Error())

		v9 := fincen.RestrictString9("SA")
		sample.RawZIPCode = &v9
		require.NoError(t, sample.Validate(PartyTransmitter))
	})

	t.Run("PhoneNumberType", func(t *testing.T) {
		var sample PhoneNumberType

		require.Equal(t, "The PhoneNumberText is a required field", sample.Validate().Error())
		require.Equal(t, "The PhoneNumberText is a required field", sample.Validate("INVALID").Error())
		require.Equal(t, "The PhoneNumberText is a required field", sample.Validate(PartyTransmitter).Error())

		v16 := fincen.RestrictString16("8005551212")
		sample.PhoneNumberText = &v16
		require.NoError(t, sample.Validate())
		require.NoError(t, sample.Validate(PartyTransmitter))
	})

	t.Run("PartyIdentificationType", func(t *testing.T) {
		var sample PartyIdentificationType

		require.Equal(t, "The PartyIdentificationCode has invalid value", sample.Validate().Error())
		require.Equal(t, "The PartyIdentificationCode has invalid value", sample.Validate("INVALID").Error())
		require.Equal(t, "The PartyIdentificationNumberText is a required field", sample.Validate(PartyBusiness).Error())
		require.Equal(t, "The PartyIdentificationNumberText is a required field", sample.Validate(PartyTransmitter).Error())
		n := fincen.RestrictString25("SAMPLE")
		sample.PartyIdentificationNumberText = &n
		require.Equal(t, "The PartyIdentificationTypeCode has invalid value", sample.Validate(PartyTransmitter).Error())
	})

	t.Run("CurrencyTransactionActivityType", func(t *testing.T) {
		var sample CurrencyTransactionActivityType
		require.Equal(t, "The CurrencyTransactionActivityDetail has invalid min & max range", sample.Validate().Error())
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

	t.Run("person on whose behalf legal name in last name", func(t *testing.T) {
		party := load(t, PartyPerson)
		require.NotNil(t, party.PartyName[0].RawEntityIndividualLastName)
	})

	t.Run("person on whose behalf without PartyNameTypeCode", func(t *testing.T) {
		party := load(t, PartyPerson)
		for _, n := range party.PartyName {
			n.PartyNameTypeCode = nil
		}
		require.ErrorContains(t, party.Validate(), "PartyNameTypeCode is a required field (PartyNameType)")
	})

	t.Run("transmitter name that is not the legal name", func(t *testing.T) {
		party := load(t, PartyTransmitter)
		party.PartyName[0].PartyNameTypeCode = fincen.Ptr(ValidatePartyNameCodeType(fincen.IndicateDoingBusiness))
		require.ErrorContains(t, party.Validate(), "PartyNameTypeCode has invalid value (PartyNameType)")
	})

	t.Run("transmitter address without RawCityText", func(t *testing.T) {
		party := load(t, PartyTransmitter)
		party.Address.RawCityText = nil
		require.ErrorContains(t, party.Validate(), "RawCityText is a required field (AddressType)")
	})

	t.Run("business identification without number", func(t *testing.T) {
		party := load(t, PartyBusiness)
		party.PartyIdentification[0].PartyIdentificationNumberText = nil
		require.ErrorContains(t, party.Validate(), "PartyIdentificationNumberText is a required field (PartyIdentificationType)")
	})
}

func TestPartyBirthDateText(t *testing.T) {
	party := func(date string) PartyType {
		value := fincen.DateYYYYMMDDOrBlankType(date)
		return PartyType{
			ActivityPartyTypeCode:   PartyTransmitterContact,
			PartyName:               []*PartyNameType{},
			IndividualBirthDateText: &value,
		}
	}

	for _, date := range []string{"", "19750101", "19750000", "19750100", "19750001"} {
		p := party(date)
		require.NoError(t, p.Validate(), date)
		require.Equal(t, fincen.DateYYYYMMDDOrBlankType(date), *p.IndividualBirthDateText, date)
	}

	for _, date := range []string{"1975", "19751300", "19750132", "x19750101", "197501011"} {
		require.ErrorContains(t, party(date).Validate(), "IndividualBirthDateText", date)
	}
}
