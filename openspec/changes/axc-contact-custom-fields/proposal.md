# Proposal: contact custom fields as data, not struct fields

Drafted 2026-12-09 (AEST).
Trigger: two new aXcelerate contact custom fields, needed by the ActiveCampaign sync and other integrations.

| Label | Variable name | Type | Values |
|---|---|---|---|
| Active Campaign | `activeCampaignId` | text | ActiveCampaign contact ID |
| Marketing Consent | `marketingConsent` | radio | `Yes`, `No` |

## Why

Contact custom fields are hard-coded today: `Contact` has five `CustomField*` struct fields
(`CUSTOMFIELD_CONCERNSABOUTTHECOURSE`, `_QRCODE`, `_THIRDPARTYDEC`, `_THIRDPARTYEMPLOYEREMAIL2`,
`_THIRDPARTYEMPLOYERNAME`). Any field that isn't one of those is dropped when the response is decoded,
so the two new fields can't be read without a library release, and the next field added in aXcelerate
hits the same problem. Writing a custom field means each caller has to know the
`customField_<variableName>` parameter convention and put the string together itself, and nothing
checks that a radio field gets one of its allowed options.

## What Changes

- **Every custom field is kept.** `Contact` gains `CustomFields`, filled from every `CUSTOMFIELD_*`
  key in a contact response (get, search, create, update). Lookup is by variable name and ignores case
  (`activeCampaignId` finds `CUSTOMFIELD_ACTIVECAMPAIGNID`). Values can be a string, a list (multi-select)
  or null. `String(name)`, `Strings(name)` and `Has(name)` read them, and Has tells "not set" apart from "empty".
- **Typed helpers for the two new fields.**
  - `Contact.ActiveCampaignID() (string, bool)`.
  - `Contact.MarketingConsent() Consent`, which is `ConsentYes`, `ConsentNo` or `ConsentUnknown`.
    Unset or unrecognised is **Unknown**, never mapped to Yes or No. What Unknown means for marketing is
    the consumer's policy, not the library's: checkout and to-activecampaign apply their own.
- **Writing custom fields.** `CustomFieldParams` builds `customField_<variableName>` parameters for
  `ContactCreate`/`ContactUpdate` (lists as JSON arrays). `SetActiveCampaignID` and `SetMarketingConsent` are
  typed setters, and the consent setter accepts only Yes/No. aXcelerate stores any text in a radio field (it accepted `Maybe` in the
  2026-12-09 test), so this check is the only guard.
- **Constants** `CustomFieldActiveCampaignID` and `CustomFieldMarketingConsent` hold the variable names, so other
  systems' IDs can be added the same way: add the field in aXcelerate, then add a constant and, if worthwhile, a typed helper.
- **Tests**, using fixtures that contain the new keys, unknown keys, lists and nulls. **README**: a "Custom fields" section.

## Capabilities

### New Capabilities

- `contact-custom-fields`: every contact custom field is readable by variable name, and the ActiveCampaign ID
  and marketing consent have typed, safe accessors and setters.

### Modified Capabilities

None.

## Impact

- **Not breaking.** The five existing `CustomField*` struct fields stay, and their values also show up in `CustomFields`.
  The plan is to mark them `// Deprecated:` in favour of `CustomFields`, not remove them.
- **Out of scope:** enrolment custom fields (`ContactEnrolment`'s 20 hard-coded `Customfield*`). The same `CustomFields` type
  can be used there in a follow-up change. The ActiveCampaign sync itself lives in its consumer, not this library.
- **Verified live 2026-12-09** (design D3) on contact 14518907. Its values were restored to null afterwards.
- **Consumers:** checkout (direct dependency, pinned 2025-09), to-activecampaign (main reader and writer), enrolment-worker
  (writes its own form params; no bump needed).
