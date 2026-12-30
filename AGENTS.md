# Maintenance analysis

- Run `go test ./internal/cli ./internal/agent ./internal/guiapp ./internal/guirpc ./internal/runner ./internal/llm` for the shared CLI and desktop analysis path.
- Check concurrent reads and model voting with `go test -race ./internal/cli ./internal/agent -run 'TestReview|TestRecentStep|TestParallelChecks|TestObserveExecuted'`. The reviewer tests use local fixtures.

- Verify desktop changes with `swift test --package-path macos`, `go test -tags gui ./cmd/omega-gui` and `node --input-type=module --check < cmd/omega-gui/frontend/app.js`.
- Test review cancellation, update verification and plan preflight with `go test -race ./internal/cli ./internal/guiapp ./internal/guirpc ./internal/agent -run 'TestReview|TestVerifiedUpdate|TestPlanTimeout|TestPlanRechecks'`.
