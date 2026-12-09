## ADDED Requirements

### Requirement: Every contact custom field is captured
A decoded `Contact` SHALL hold every `CUSTOMFIELD_*` key of its JSON in `CustomFields`, looked up by variable name without regard to case.

#### Scenario: Field unknown to the library
- **WHEN** a contact response contains `"CUSTOMFIELD_ACTIVECAMPAIGNID": "12345"`
- **THEN** `c.CustomFields.String("activeCampaignId")` returns `"12345", true`

#### Scenario: Multi-value and null
- **WHEN** the response contains `"CUSTOMFIELD_X": ["a","b"]` and `"CUSTOMFIELD_Y": null`
- **THEN** `Strings("x")` returns `["a","b"]`, and `Has("y")` is true while `String("y")` returns `"", false`

#### Scenario: Round trip
- **WHEN** a decoded contact is marshalled to JSON and decoded again
- **THEN** its `CustomFields` are unchanged

### Requirement: Marketing consent is tri-state
`Contact.MarketingConsent()` SHALL return `ConsentYes` or `ConsentNo` only for a stored Yes or No, and `ConsentUnknown` otherwise.

#### Scenario: Field not set
- **WHEN** the contact has no `CUSTOMFIELD_MARKETINGCONSENT`
- **THEN** `MarketingConsent()` returns `ConsentUnknown`

### Requirement: Custom fields can be written by variable name
`CustomFieldParams` SHALL produce `customField_<variableName>` request parameters, and `SetMarketingConsent` SHALL reject any value other than Yes or No.

#### Scenario: Setting the ActiveCampaign ID
- **WHEN** `SetActiveCampaignID(params, "12345")` is applied and passed to `ContactUpdate`
- **THEN** the request carries `customField_activeCampaignId=12345`
