# Proposal: parse aXcelerate times in their real time zone

Work item: chrisjoyce911/axcelerate#1
Drafted 2026-12-03 (AEST). 
Companion: AWFA `common` change `brisbane-time`; consumers to-lmsdb, webhook-events, datafeed.

## Why

Every `time_format`-tagged field is parsed by `github.com/liamylian/jsontime/v2`,
which uses `time.Local` when a field has no `time_location` tag. None has one.
So the result depends on the TZ of whichever process parses the payload, and the
four fields aXcelerate sends **in UTC** are read as **local** times:

| Field | Struct | Sent as |
|---|---|---|
| `LASTUPDATEDUTC` | `Instance.LastUpdatedUTC` (courseInstance.go) | UTC, `2006-01-02 15:04` |
| `LASTUPDATEDUTC` | `Enrolment.LastUpdateUTC` (courseEnrolments.go) | UTC |
| `LASTUPDATEDUTC` | `InstanceDetail.LastUpdatedUTC` (coursesInstanceDetail.go, untagged) | UTC |
| `CONSULTANTUPDATEDDATETIMEUTC` | `Trainer` (trainer.go) | UTC |

In the fleet's containers (`TZ=Australia/Brisbane`) each is 10 hours early. Services
compensate with a `helpers.ConvertToUTC` that re-stamps the wall clock as UTC and
then returns local time; it adds another 10 hours every time it is applied to an
already-converted value. The result in production, measured 2026-12-03:
`lms.instance.last_update` is 30 hours ahead of UTC on the update path and 40 hours on
the create path (152 rows in the future), and webhook-events publishes
`"LASTUPDATEDUTC":"2026-12-03T22:40:00+10:00"` for a change made at 12:40 AEST.

## What Changes

- **UTC fields** get `time_location:"UTC"`, and the untagged `InstanceDetail.LastUpdatedUTC`
  gets `time_format:"axc_date_hours" time_location:"UTC"`. They then hold the right instant
  in any process TZ.
- **Local fields** (`axc_date`, `axc_datetime`, `axc_date_hours` without UTC in the name,
  `axc_time*`) get `time_location:"Australia/Brisbane"`, the aXcelerate account's zone, so the
  parse no longer depends on the process TZ. In Brisbane-TZ containers this changes nothing.
- **A helper** `axcelerate.Brisbane` (`*time.Location`), loaded once, for callers that want
  to render times for people or for the LMS.
- **Tests** pin every tagged field: a fixed payload parses to the same instant under
  `TZ=UTC` and `TZ=Australia/Brisbane`.
- **README**: a "Times" section stating which fields are UTC, which are account-local, and
  that callers must not re-convert.

## Capabilities

### New Capabilities

- `time-locations`: every parsed aXcelerate time carries its true instant, independent of
  the parsing process's time zone.

### Modified Capabilities

None.

## Impact

- **Breaking for anyone compensating**: a consumer that applies `ConvertToUTC` (or any
  re-stamp) to the UTC fields would be shifted the other way once it upgrades. Found by grep
  on 2026-12-03: **to-lmsdb** (6 files) and **webhook-events** (3 files) call `ConvertToUTC`;
  **datafeed** reads `LastUpdatedUTC` (to be checked). Each must drop its compensation **in
  the same MR** that bumps this module.
- **Pinned versions protect everyone else**: 26 repos pin this module; nothing changes for a
  repo until it upgrades. The 23 that never read the UTC fields gain only the explicit
  Brisbane location on local fields, which is what they get today in Brisbane-TZ containers.
- **No change** to the API calls, the request side, or any exported type's shape.
