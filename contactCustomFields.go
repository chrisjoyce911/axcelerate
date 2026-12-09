package axcelerate

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	jsontime "github.com/liamylian/jsontime/v2/v2"
)

// Variable names of the contact custom fields this library knows about. Use
// them with CustomFields lookups and CustomFieldParams.Set. They keep the case
// set in aXcelerate (Settings > Custom Fields), because writes use it as is.
const (
	// CustomFieldActiveCampaignID ("Active Campaign", text) holds the contact's
	// ActiveCampaign contact ID.
	CustomFieldActiveCampaignID = "activeCampaignId"
	// CustomFieldMarketingConsent ("Marketing Consent", radio) is "Yes" or "No".
	CustomFieldMarketingConsent = "marketingConsent"
)

// customFieldKeyPrefix is how aXcelerate names custom fields in responses:
// CUSTOMFIELD_ followed by the upper-cased variable name.
const customFieldKeyPrefix = "CUSTOMFIELD_"

// customFieldParamPrefix is how custom fields are written: customField_
// followed by the variable name, case preserved.
const customFieldParamPrefix = "customField_"

// CustomFieldValue is one custom field as aXcelerate returned it.
//
// A text, radio or date field has one value; a multi-select (checkbox) field
// has one per option chosen. A field that is set to nothing comes back as JSON
// null (Null is true, Values is empty); an unticked multi-select comes back as
// [] (Null is false, Values is empty).
type CustomFieldValue struct {
	Values []string
	Null   bool
}

// String is the first value, or "" when there is none.
func (v CustomFieldValue) String() string {
	if len(v.Values) == 0 {
		return ""
	}
	return v.Values[0]
}

// CustomFields holds a contact's custom fields, keyed by upper-cased variable
// name without the CUSTOMFIELD_ prefix. Look fields up with the methods, which
// take the variable name in any case.
type CustomFields map[string]CustomFieldValue

func customFieldKey(name string) string {
	return strings.ToUpper(strings.TrimPrefix(strings.ToUpper(name), customFieldKeyPrefix))
}

// Has reports whether the response included the field at all, even as null.
// aXcelerate returns every custom field defined for contacts, so false usually
// means the field doesn't exist (wrong name, or a payload from before it was added).
func (cf CustomFields) Has(name string) bool {
	_, ok := cf[customFieldKey(name)]
	return ok
}

// Get returns the field's value and whether the response included it.
func (cf CustomFields) Get(name string) (CustomFieldValue, bool) {
	v, ok := cf[customFieldKey(name)]
	return v, ok
}

// String returns the field's first value, trimmed. ok is false when the field
// is missing, null or blank, so "set to something" is a single check.
func (cf CustomFields) String(name string) (value string, ok bool) {
	v := strings.TrimSpace(cf[customFieldKey(name)].String())
	return v, v != ""
}

// Strings returns every value of a multi-select field (nil when there are none).
func (cf CustomFields) Strings(name string) []string {
	v := cf[customFieldKey(name)].Values
	if len(v) == 0 {
		return nil
	}
	return append([]string(nil), v...)
}

// Names returns the variable names present, upper-cased and sorted.
func (cf CustomFields) Names() []string {
	names := make([]string, 0, len(cf))
	for k := range cf {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func parseCustomFieldValue(raw json.RawMessage) CustomFieldValue {
	s := strings.TrimSpace(string(raw))
	switch {
	case s == "" || s == "null":
		return CustomFieldValue{Null: true}
	case s[0] == '"':
		var str string
		if json.Unmarshal(raw, &str) == nil {
			return CustomFieldValue{Values: []string{str}}
		}
	case s[0] == '[':
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) == nil {
			vals := []string{}
			for _, it := range items {
				if v := parseCustomFieldValue(it); !v.Null {
					vals = append(vals, v.Values...)
				}
			}
			return CustomFieldValue{Values: vals}
		}
	}
	// A number, bool or anything else: keep its JSON text.
	return CustomFieldValue{Values: []string{s}}
}

func (v CustomFieldValue) rawJSON() interface{} {
	if v.Null {
		return nil
	}
	if len(v.Values) == 1 {
		return v.Values[0]
	}
	return v.Values
}

// Consent is a contact's Marketing Consent answer as stored in aXcelerate.
//
// ConsentUnknown means the field is blank or holds something other than Yes or
// No. The library doesn't say what that means for marketing: each consumer
// applies its own policy.
type Consent int

const (
	ConsentUnknown Consent = iota
	ConsentYes
	ConsentNo
)

func (c Consent) String() string {
	switch c {
	case ConsentYes:
		return "Yes"
	case ConsentNo:
		return "No"
	}
	return "Unknown"
}

// ParseConsent reads a stored Marketing Consent value: "Yes" or "No" in any
// case, with surrounding spaces ignored. Anything else is ConsentUnknown.
func ParseConsent(s string) Consent {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yes":
		return ConsentYes
	case "no":
		return ConsentNo
	}
	return ConsentUnknown
}

// ActiveCampaignID returns the contact's ActiveCampaign contact ID, and false
// when none is recorded.
func (c Contact) ActiveCampaignID() (string, bool) {
	return c.CustomFields.String(CustomFieldActiveCampaignID)
}

// MarketingConsent returns the contact's Marketing Consent answer. A blank or
// unrecognised value is ConsentUnknown; what that means is the caller's policy.
func (c Contact) MarketingConsent() Consent {
	v, _ := c.CustomFields.String(CustomFieldMarketingConsent)
	return ParseConsent(v)
}

// CustomFieldParams builds custom field parameters for ContactCreate and
// ContactUpdate. Merge them into the request with Apply.
//
//	p := axcelerate.CustomFieldParams{}
//	p.SetActiveCampaignID("12345")
//	if err := p.SetMarketingConsent(axcelerate.ConsentYes); err != nil { ... }
//	contact, _, err := client.Contact.ContactUpdate(id, p.Apply(nil))
type CustomFieldParams map[string]string

// Set writes a text, radio or date field. An empty value clears the field
// (aXcelerate then returns it as null). name is the variable name, written in
// the case it has in aXcelerate.
func (p CustomFieldParams) Set(name, value string) {
	p[customFieldParamPrefix+strings.TrimPrefix(name, customFieldParamPrefix)] = value
}

// SetMulti writes a multi-select field as a JSON array.
func (p CustomFieldParams) SetMulti(name string, values []string) {
	if values == nil {
		values = []string{}
	}
	b, _ := json.Marshal(values)
	p.Set(name, string(b))
}

// Clear blanks a field.
func (p CustomFieldParams) Clear(name string) { p.Set(name, "") }

// SetActiveCampaignID records the contact's ActiveCampaign contact ID.
func (p CustomFieldParams) SetActiveCampaignID(id string) {
	p.Set(CustomFieldActiveCampaignID, strings.TrimSpace(id))
}

// SetMarketingConsent writes Yes or No. ConsentUnknown is rejected: use
// Clear(CustomFieldMarketingConsent) to blank the field on purpose. The check
// is here because aXcelerate stores any text in a radio field, options or not.
func (p CustomFieldParams) SetMarketingConsent(c Consent) error {
	switch c {
	case ConsentYes, ConsentNo:
		p.Set(CustomFieldMarketingConsent, c.String())
		return nil
	}
	return fmt.Errorf("axcelerate: marketing consent must be Yes or No, got %v", c)
}

// Apply copies the custom fields into parms (a new map when parms is nil) and
// returns it.
func (p CustomFieldParams) Apply(parms map[string]string) map[string]string {
	if parms == nil {
		parms = make(map[string]string, len(p))
	}
	for k, v := range p {
		parms[k] = v
	}
	return parms
}

var contactTimeFormatsOnce sync.Once

func registerContactTimeFormats() {
	contactTimeFormatsOnce.Do(func() {
		jsontime.AddTimeFormatAlias("axc_date_hours", "2006-01-02 15:04")
		jsontime.AddTimeFormatAlias("axc_date", "2006-01-02")
	})
}

// contactFields is Contact without its methods, so decoding it doesn't recurse.
type contactFields Contact

// UnmarshalJSON decodes a contact and collects every CUSTOMFIELD_* key into
// CustomFields, including fields this library has no struct field for.
func (c *Contact) UnmarshalJSON(data []byte) error {
	registerContactTimeFormats()
	var fields contactFields
	if err := jsontime.ConfigWithCustomTimeFormat.Unmarshal(data, &fields); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	fields.CustomFields = nil
	for k, v := range raw {
		if len(k) > len(customFieldKeyPrefix) && strings.EqualFold(k[:len(customFieldKeyPrefix)], customFieldKeyPrefix) {
			if fields.CustomFields == nil {
				fields.CustomFields = CustomFields{}
			}
			fields.CustomFields[customFieldKey(k)] = parseCustomFieldValue(v)
		}
	}
	*c = Contact(fields)
	return nil
}

// MarshalJSON writes the contact in aXcelerate's shape, with CustomFields as
// CUSTOMFIELD_* keys. Where a deprecated CustomField* struct field and
// CustomFields both hold a field, CustomFields wins.
func (c Contact) MarshalJSON() ([]byte, error) {
	registerContactTimeFormats()
	b, err := jsontime.ConfigWithCustomTimeFormat.Marshal(contactFields(c))
	if err != nil || len(c.CustomFields) == 0 {
		return b, err
	}
	var out map[string]interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	for k, v := range c.CustomFields {
		out[customFieldKeyPrefix+k] = v.rawJSON()
	}
	return json.Marshal(out)
}
