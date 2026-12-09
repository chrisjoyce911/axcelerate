package axcelerate

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decodeContactFixture(t *testing.T) Contact {
	t.Helper()
	var c Contact
	require.NoError(t, c.UnmarshalJSON([]byte(LoadTestData("contact_custom_fields.json"))))
	return c
}

func TestContact_CustomFieldsCaptured(t *testing.T) {
	c := decodeContactFixture(t)

	assert.Equal(t, 708861, c.ContactID)
	assert.Equal(t, 2026, c.LastUpdated.Year(), "time formats still apply")

	v, ok := c.CustomFields.String("activeCampaignId")
	assert.True(t, ok)
	assert.Equal(t, "12345", v)
	for _, name := range []string{"ACTIVECAMPAIGNID", "activecampaignid", "CUSTOMFIELD_ACTIVECAMPAIGNID"} {
		got, _ := c.CustomFields.String(name)
		assert.Equal(t, "12345", got, name)
	}

	assert.Equal(t, []string{"AED", "Oxygen"}, c.CustomFields.Strings("hasEquipment"))

	assert.True(t, c.CustomFields.Has("qrCode"), "null field is present")
	_, ok = c.CustomFields.String("qrCode")
	assert.False(t, ok, "null field has no value")
	qr, _ := c.CustomFields.Get("qrCode")
	assert.True(t, qr.Null)

	assert.False(t, c.CustomFields.Has("noSuchField"))
	assert.Len(t, c.CustomFields.Names(), 8)

	// The deprecated struct fields still decode.
	require.NotNil(t, c.CustomFieldThirdPartyDec)
	assert.Equal(t, "No", *c.CustomFieldThirdPartyDec)
}

func TestContact_TypedAccessors(t *testing.T) {
	c := decodeContactFixture(t)
	id, ok := c.ActiveCampaignID()
	assert.True(t, ok)
	assert.Equal(t, "12345", id)
	assert.Equal(t, ConsentYes, c.MarketingConsent())

	var empty Contact
	_, ok = empty.ActiveCampaignID()
	assert.False(t, ok)
	assert.Equal(t, ConsentUnknown, empty.MarketingConsent())
}

func TestParseConsent(t *testing.T) {
	for in, want := range map[string]Consent{
		"Yes": ConsentYes, " yes ": ConsentYes, "YES": ConsentYes,
		"No": ConsentNo, "no": ConsentNo,
		"": ConsentUnknown, "Maybe": ConsentUnknown, "Y": ConsentUnknown,
	} {
		assert.Equal(t, want, ParseConsent(in), in)
	}
	assert.Equal(t, "Unknown", ConsentUnknown.String())
}

func TestContact_ConsentNullIsUnknown(t *testing.T) {
	var c Contact
	require.NoError(t, json.Unmarshal([]byte(`{"CONTACTID":1,"CUSTOMFIELD_MARKETINGCONSENT":null,"CUSTOMFIELD_ACTIVECAMPAIGNID":"  "}`), &c))
	assert.Equal(t, ConsentUnknown, c.MarketingConsent())
	_, ok := c.ActiveCampaignID()
	assert.False(t, ok, "blank ID is not an ID")
}

func TestContact_RoundTrip(t *testing.T) {
	c := decodeContactFixture(t)
	b, err := json.Marshal(c)
	require.NoError(t, err)

	var raw map[string]interface{}
	require.NoError(t, json.Unmarshal(b, &raw))
	assert.Equal(t, "12345", raw["CUSTOMFIELD_ACTIVECAMPAIGNID"])
	assert.Nil(t, raw["CUSTOMFIELD_QRCODE"])
	assert.Equal(t, "2026-12-09 14:23", raw["LASTUPDATED"])

	var back Contact
	require.NoError(t, json.Unmarshal(b, &back))
	assert.Equal(t, c.CustomFields, back.CustomFields)
	assert.Equal(t, c.ContactID, back.ContactID)
}

func TestCustomFieldParams(t *testing.T) {
	p := CustomFieldParams{}
	p.SetActiveCampaignID(" 12345 ")
	require.NoError(t, p.SetMarketingConsent(ConsentNo))
	p.SetMulti("hasEquipment", []string{"AED"})
	p.Clear("qrCode")

	assert.Error(t, p.SetMarketingConsent(ConsentUnknown))
	assert.Error(t, p.SetMarketingConsent(Consent(99)))

	got := p.Apply(map[string]string{"givenName": "Joe"})
	assert.Equal(t, map[string]string{
		"givenName":                    "Joe",
		"customField_activeCampaignId": "12345",
		"customField_marketingConsent": "No",
		"customField_hasEquipment":     `["AED"]`,
		"customField_qrCode":           "",
	}, got)
}

func TestContactService_CustomFieldsEndToEnd(t *testing.T) {
	body := LoadTestData("contact_custom_fields.json")
	var gotQuery map[string][]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		if r.URL.Path == "/api/contacts/search" {
			_, _ = w.Write([]byte("[" + body + "]"))
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	client, err := NewClient("api", "ws", BaseURL(srv.URL))
	require.NoError(t, err)

	c, _, err := client.Contact.GetContact(708861)
	require.NoError(t, err)
	assert.Equal(t, ConsentYes, c.MarketingConsent())

	list, _, err := client.Contact.ContactSearch(map[string]string{"q": "Joe"})
	require.NoError(t, err)
	require.Len(t, list, 1)
	id, _ := list[0].ActiveCampaignID()
	assert.Equal(t, "12345", id)

	p := CustomFieldParams{}
	p.SetActiveCampaignID("12345")
	require.NoError(t, p.SetMarketingConsent(ConsentYes))
	u, _, err := client.Contact.ContactUpdate(708861, p.Apply(nil))
	require.NoError(t, err)
	assert.Equal(t, []string{"12345"}, gotQuery["customField_activeCampaignId"])
	assert.Equal(t, []string{"Yes"}, gotQuery["customField_marketingConsent"])
	assert.Equal(t, ConsentYes, u.MarketingConsent())
}
