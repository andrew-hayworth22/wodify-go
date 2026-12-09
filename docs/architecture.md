# Architecture

## Layout

| Path | Purpose |
|---|---|
| `wodify.go` | Top-level `Client`; holds one sub-client per domain (`Leads`, `Clients`, …) |
| `options.go` | `With*` functional options (`WithAPIKey`, `WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithMaxRetries`) |
| `errors.go` | Public sentinel errors, re-exported from `internal/` |
| `requests.go` | `NewPaginationRequest`, `SortAscending`, `SortDescending` |
| `version.go` | Re-exports `internal/version.Version` |
| `models/` | Entity types (`Lead`, `Client`, `Employee`, `Location`, …) and shared value types (`Date`, `DateTime`, …) |
| `leads/`, `clients/`, `customers/` | Domain packages. `leads` is the reference implementation |
| `utils/` | Lookup endpoints (countries, states, genders, …) |
| `internal/httpclient` | HTTP transport, retries, rate limiting, API error parsing |
| `internal/query` | Generic query builder for `/search` endpoints; rejects reserved characters (`ErrReservedChar`) |
| `internal/request` | Shared list/search request types and pagination |
| `internal/sort` | Generic sort type |
| `internal/testutil` | Test-only helpers. Not part of the public API |
| `internal/version` | `Version` and `UserAgent` constants |
| `examples/<domain>/<name>/` | Runnable `main` programs, one per Makefile example target |

## Domain package shape

Each domain package contains:

- `http_client.go`: `type Client struct { hc *httpclient.Client }` and `New(hc)`.
- `doc.go`: the package doc comment.
- One file per resource (e.g. `leads.go`, `bookings.go`, `tags.go`). Each file holds, in order:
  1. **Client methods** on `*Client`
  2. **Request types**: a `<X>Field` string type with `<X>Field<Name>` constants; `<X>ListRequest` / `<X>SearchRequest` (aliases of `request.ListRequest[F]` / `request.SearchRequest[F]`) with `New<X>ListRequest` / `New<X>SearchRequest` constructors; and `New<X>Query()`
  3. **Response types**: `<X>ListResponse` and so on. These wrap entity types from `models/` (e.g. `models.LeadStatus`).
- `<domain>_test.go` and a `testdata/` folder of JSON fixtures.

There are **no** `service.go`, `request.go` or `response.go` files. Methods and their types live together in the resource file.

## Naming

- **Methods:** `Get` fetches one item by ID. `List<X>s` / `Search<X>s` fetch collections. The spec says "Get Locations" for a collection; that becomes `ListLocations`. Actions use the verb (`Deactivate`, `Convert`, `AddTags`).
- **Fields:** Go names are the spec's JSON names in PascalCase, with initialisms capitalized (`ID`, `URL`, `IANA`, `ABN`). A field holding a display name next to its ID gets a `Name` suffix: `state_id`/`state` → `StateID`/`StateName`, `lead_owner` → `LeadOwnerName`.
- **`<X>Field` constants:** the API lets you filter (`q`) on every attribute you can sort on, so one `<X>Field` type serves both `sort` and the query builder. Spec pages rarely list these attributes (`sort` is "any snake_cased attribute", `q` is "Search Value"), so add one constant per scalar field in the response (skip arrays and nested objects), as `clients.ClientField` does.
- **Types:** use the spec's types (`int64` for `int64` IDs, `float64` for `number`). Dates use `models.Date` and timestamps use `models.DateTime`. Embed `models.Created` / `models.Updated` for `created` / `updated` objects.
- **Where types live:** every entity the API returns goes in `models/` (`models.Lead`, `models.Employee`, `models.Location`), along with its nested types (`models.LeadStatus`, `models.EmployeeCustomField`), even if only one domain uses it. The domain package keeps the `<X>Field` constants, request and response wrappers, and the slimmer `<X>ListItem` rows that list endpoints return (`leads.LeadListItem`, `customers.EmployeeListItem`).

## Request flow

```
client.Leads.List(ctx, req)
  → req.ToQuery()                     // pagination, sort and query become url.Values
  → c.hc.Do(ctx, method, path, query, body, &out)
      → internal/httpclient: auth header, retries on 429, maps status codes to sentinels
```

Methods return `(nil, err)` on failure, never a pointer to an empty value.

## Versioning

Releases are git tags (`vX.Y.Z`). The matching constant lives in `internal/version/version.go` and is re-exported by the root `version.go`. See [releasing.md](releasing.md).
