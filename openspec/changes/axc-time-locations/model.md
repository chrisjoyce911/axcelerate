# Model

## Skipped

Parsing change only: each field is parsed once by one goroutine from an immutable payload. There is no shared state, no concurrent writer and no retry. The rollout ordering in design D4 is a deployment sequence between two services, covered by its own checks, not a concurrent protocol.
