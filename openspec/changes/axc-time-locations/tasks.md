# Tasks

Work item: chrisjoyce911/axcelerate#1

## 1. Library

- [ ] 1.1 Confirm the aXcelerate account time zone (settings) is Australia/Brisbane (design D2)
- [ ] 1.2 Add `time_location:"UTC"` to the four UTC fields; tag `InstanceDetail.LastUpdatedUTC` with its format too
- [ ] 1.3 Add `time_location:"Australia/Brisbane"` to every other `time_format`-tagged field (34 today: 18 `axc_date_hours`, 10 `axc_date`, 2 `axc_datetime`, 2 `axc_time_long`, less the UTC ones)
- [ ] 1.4 Export `Brisbane *time.Location`
- [ ] 1.5 Tests: each tagged field parses to the same instant under `TZ=UTC` and `TZ=Australia/Brisbane`; a test that fails if a new `time_format` field lacks `time_location` (reflection over exported structs)
- [ ] 1.6 README "Times" section
- [ ] 1.7 `go test ./...` green; push to `main`, note the pseudo-version

## 2. Consumers (separate MRs, design D4 order)

- [ ] 2.1 webhook-events: bump, remove `ConvertToUTC` (`axc/AddInstance.go`, `axc/AddInstanceDetails.go`), test that the published `LASTUPDATEDUTC` is the true instant
- [ ] 2.2 to-lmsdb: bump, remove `ConvertToUTC` and `helpers/time.go` (to-lmsdb change `brisbane-time`), deployed right after 2.1
- [ ] 2.3 datafeed: check its `LastUpdatedUTC` use; bump with any fix
- [ ] 2.4 After a day: `lms.instance.last_update` within minutes of `instance_history.recorded_at` for new rows

## 3. Lifecycle

- [ ] 3.1 Archive this change once 2.4 holds
- [ ] 3.2 Close chrisjoyce911/axcelerate#1 (https://github.com/chrisjoyce911/axcelerate/issues/1) only after this spec has been applied, implemented behaviour accepted and the change archived; verify acceptance, post links to the implementation MR(s), verification and the archive commit on that exact item, then close it.
