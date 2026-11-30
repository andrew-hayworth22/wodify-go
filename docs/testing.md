# Testing

## Running

- `make check`: **run this before finishing any change.** It runs gofmt, lint, all tests and a full build (including examples), and prints only failures.
- `make test`: all packages with coverage
- `make test-<pkg>`: `test-wodify`, `test-models`, `test-internal`, `test-utils`, `test-leads`, `test-clients`
- `make profile-test`: coverage profile, opens an HTML report
- `make lint`: golangci-lint v2 (config in `.golangci.yml`; gofmt, goimports and all staticcheck checks)

CI (`.github/workflows/ci.yml`) runs `go test ./...` with coverage (uploaded to Codecov) and golangci-lint on every push and PR to `main`.

## Conventions

- Tests are black-box (`package leads_test`) and call `t.Parallel()`.
- They never hit the real API. `internal/testutil` provides a mock server:
  - `testutil.NewEndpoint(t, method, path, status, opts...)` declares an expected call. Options include `WithResponseBody`, `WithExpectedRequestBody`, `WithExpectedRequestPagination`, `WithExpectedRequestSort`, `WithExpectedRequestQuery`, `WithExpectedCount` and `WithRateLimitingCount`.
  - `testutil.NewWodifyClient(t, apiKey, maxRetries, endpoints...)` returns an `*httpclient.Client` wired to that server.
  - `testutil.MustReadJSONFixture(t, "testdata/x.json")` loads a fixture.
  - Error doubles (`MarshalError`, `ReadError`, `TransportError`, `TransportReadError`) cover failure paths.
- Tests are table-driven: one `testCases` slice per package with `{name, endpoint, run}` entries.
- Each method should cover the success path, API error mapping (`err != nil`, `resp == nil`), and (for search) a query containing a reserved character such as `|`, asserting `errors.Is(err, wodify.ErrInvalidQuery)`.
## Fixtures

- Name fixtures `testdata/<resource>[_<variant>].json`, for example `lead_list.json` or `tag_add.json`.
- Success tests decode the fixture, re-encode the result and compare it to the fixture with `AssertJSONEqual`. So a fixture must survive that round trip byte-for-byte:
  - **Timestamps** (`models.DateTime`) use `"2006-01-02T15:04:05"`: no `Z`, no offset, no fractional seconds. The spec's `date-time` label doesn't change this.
  - **Dates** (`models.Date`) use `"2006-01-02"`.
  - Include **every** field in the struct. A field missing from the fixture reappears as a zero value when re-encoded and fails the comparison.
  - Don't put JSON keys in the fixture that the struct lacks; they're dropped on re-encode.
- Use realistic values (real-looking names, IDs and addresses) so the fixture also works as documentation.
