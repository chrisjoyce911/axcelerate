# Design

## D1. Capture: a custom `UnmarshalJSON` on `Contact`

`Contact.UnmarshalJSON` decodes into an alias type using the same jsontime config, so the time formats still apply.
It then decodes the same bytes into `map[string]json.RawMessage` and copies every key with the `CUSTOMFIELD_`
prefix into `CustomFields`. Putting the capture in the type, rather than in each service method, means
`GetContact`, `SearchContacts`, `ContactSearch`, `ContactCreate`, `ContactUpdate` and any consumer that
unmarshals a stored contact payload (webhooks, caches) all get it. `CustomFields` has the `json:"-"` tag, and
`MarshalJSON` writes the fields back as `CUSTOMFIELD_*` keys, so a contact that is decoded and re-encoded keeps its custom fields.

## D2. Representation

```go
type CustomFieldValue struct {
    Values []string // empty with Null=true for JSON null; one entry for a scalar
    Null   bool
}
type CustomFields map[string]CustomFieldValue // key: upper-cased variable name, no prefix
```

Scalars that aren't strings (bools, numbers) are stored as their JSON text. The map keys are upper case because that's how
aXcelerate sends them, and lookups upper-case the name they're given.

## D3. Live API findings (2026-12-09, contact 14518907, restored afterwards)

1. Response keys: `CUSTOMFIELD_ACTIVECAMPAIGNID` and `CUSTOMFIELD_MARKETINGCONSENT`, `null` when unset. Every custom
   field defined for contacts is returned, set or not, and an unticked multi-select (`CUSTOMFIELD_HASEQUIPMENT`) comes back as `[]`.
2. `PUT /contact/{id}?customField_activeCampaignId=…&customField_marketingConsent=Yes` saves both values and returns them. An
   empty value clears the field to `null`. The variable-name case is as set in aXcelerate.
3. aXcelerate stores `Maybe` in the Yes/No radio field without error: no server-side check, so `SetMarketingConsent` is the guard.
4. `/contacts/search` with `customField_activeCampaignId=…` or `CUSTOMFIELD_ACTIVECAMPAIGNID=…` returns
   "The query has timed out." Searching by a custom field isn't usable, so there's no search helper. A consumer that has an
   ActiveCampaign ID and needs the aXcelerate contact keeps its own mapping (or uses the AC contact's email address).

## D4. Consent semantics

| Stored value | `MarketingConsent()` |
|---|---|
| `Yes` (any case, trimmed) | `ConsentYes` |
| `No` (any case, trimmed) | `ConsentNo` |
| unset, null, empty, anything else | `ConsentUnknown` |

The library gives Unknown no meaning. Consumer policy (decided 2026-12-09) is: blank = assumed consent for existing contacts,
`No` = opt-out, and an ActiveCampaign unsubscribe always wins. That lives in the consumers.
