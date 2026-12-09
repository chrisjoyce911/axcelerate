# Tasks

## 1. Verify (design D3)

- [x] 1.1 With a working API token, GET a contact with both fields set; record the exact keys and value shapes in a testdata fixture
- [x] 1.2 PUT `customField_marketingConsent` / `customField_activeCampaignId` on a test contact; confirm they're saved, returned, and cleared by an empty value
- [x] 1.3 Check whether `/contacts/search` filters on `customField_activeCampaignId`

## 2. Library

- [x] 2.1 `CustomFieldValue`, `CustomFields` with `String`/`Strings`/`Has`
- [x] 2.2 `Contact.UnmarshalJSON` / `MarshalJSON` capture and round trip (D1)
- [x] 2.3 Constants, `ActiveCampaignID()`, `MarketingConsent()` + `Consent` type (D4)
- [x] 2.4 `CustomFieldParams`, `SetActiveCampaignID`, `SetMarketingConsent` (Yes/No only)
- [x] 2.5 ~~`ContactSearchByCustomField`~~: not added, because the search times out (D3.4)
- [x] 2.6 Mark the five `CustomField*` struct fields `// Deprecated:`; document custom fields in the `ContactCreate`/`ContactUpdate` doc comments
- [x] 2.7 Tests for every scenario in the spec; README "Custom fields" section
- [x] 2.8 `go test ./...` green

## 3. Lifecycle

- [ ] 3.0 Tag a release (e.g. v0.x) so consumers bump to a version, not a pseudo-version
- [ ] 3.1 Consumers (ActiveCampaign sync) bump and use the accessors, in their own MRs
- [ ] 3.2 Archive this change
