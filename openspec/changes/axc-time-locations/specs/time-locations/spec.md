## ADDED Requirements

### Requirement: UTC fields parse as UTC
Every field aXcelerate sends in UTC (`LASTUPDATEDUTC`, `CONSULTANTUPDATEDDATETIMEUTC`) SHALL parse to the instant that UTC wall-clock time names, whatever the parsing process's time zone.

#### Scenario: Container on Brisbane time
- **WHEN** `{"LASTUPDATEDUTC":"2026-12-03 02:40"}` is parsed with `TZ=Australia/Brisbane`
- **THEN** the value equals `2026-12-03T02:40:00Z` (12:40 AEST)

#### Scenario: Process on UTC
- **WHEN** the same payload is parsed with `TZ=UTC`
- **THEN** the value is the same instant

### Requirement: Local fields parse as Brisbane time
Every account-local field (`axc_date`, `axc_datetime`, `axc_date_hours` not named UTC, `axc_time*`) SHALL parse in `Australia/Brisbane`, whatever the parsing process's time zone.

#### Scenario: Start date under a UTC process
- **WHEN** `{"STARTDATE":"2026-12-09 09:00:00"}` is parsed with `TZ=UTC`
- **THEN** the value equals `2026-12-09T09:00:00+10:00`

### Requirement: Parsing never re-converts
The library SHALL NOT shift a parsed time after parsing, and its README SHALL state that callers must not either.

#### Scenario: Round trip
- **WHEN** a parsed instance is marshalled with `encoding/json` and parsed again by a consumer
- **THEN** `LastUpdatedUTC` is the same instant both times
