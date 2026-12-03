# Design

## D1. Tag, don't post-process

`jsontime` already supports a per-field `time_location` tag (v2 `json.go`, `tagNameTimeLocation`),
loaded with `time.LoadLocation`. Tagging fixes the value at the only point that knows what the
string means. A post-parse `.UTC()` would not: the wrong instant is already chosen by then.

Alternative rejected: change `defaultLocale` globally to UTC. It would make every *local* field
(start and finish dates, enrolment dates, dates of birth) 10 hours wrong instead.

## D2. Local fields are Brisbane, explicitly

aXcelerate returns account-local times without an offset. The AWFA account runs on Brisbane time
(no daylight saving). Naming `Australia/Brisbane` removes the dependency on the container's TZ;
a service accidentally started with `TZ=UTC` (a test runner, a laptop) parses the same instants.

Check during implementation: the account time zone in aXcelerate settings. If it is anything but
Brisbane, the tag uses that zone instead.

## D3. Struct times stay `time.Time` with their parsed location

A UTC field's value is in `time.UTC`; a local field's in Brisbane. Callers convert for storage
or display with `.In(axcelerate.Brisbane)` (or common's `timez.Brisbane`). The instant is never
changed after the parse.

## D4. Rollout order

1. Release this module (tag a pseudo-version on `main`).
2. **webhook-events** upgrades and removes its two `ConvertToUTC` calls in one MR. From then on
   the enriched payload's `LASTUPDATEDUTC` carries the true instant (`+10:00` rendering of the
   real Brisbane time).
3. **to-lmsdb** upgrades and removes its `ConvertToUTC` calls in one MR, *after* step 2 is
   deployed: until then the payload it receives is still shifted.
4. **datafeed**: check its `LastUpdatedUTC` use; upgrade with any fix it needs.
5. Everyone else upgrades on their own schedule; no code change needed.

Between steps 2 and 3 to-lmsdb's `ConvertToUTC` still adds 10 hours to a now-correct value,
so `last_update` stays +10 hours wrong for that window (better than today's +30). Keeping the
window short is why 2 and 3 ship together.

## Risks

- **A consumer not found by grep** re-stamps the UTC fields some other way: the time-zone test in
  each upgraded consumer, plus comparing `last_update` against `instance_history.recorded_at`
  after rollout, catches it.
- **Stored values** written under the old behaviour stay wrong. Correcting them is the consumers'
  job (to-lmsdb change `brisbane-time`), not this library's.
