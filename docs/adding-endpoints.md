# Adding endpoints

Check the endpoint's path, parameters and response shape in the public API spec at https://docs.wodify.com. The index at `https://docs.wodify.com/reference` lists and links every endpoint; add `.md` to any page URL for plain Markdown. Then copy the reference method for the endpoint's shape and follow its pattern exactly.

## Reference method by shape

| Endpoint shape | Copy | File |
|---|---|---|
| Get one by ID | `leads.Get` | `leads/leads.go` |
| List with sort | `leads.ListStatuses` | `leads/statuses.go` |
| List + search (sort and `q`) | `utils.ListCountries` / `SearchCountries` | `utils/countries.go` |
| List, pagination only (no `sort`) | `leads.ListPerformanceResults` / `customers.ListLocations` | `leads/performance_results.go` |
| Sub-resource of an ID (`/x/{id}/y`) | `leads.ListBookings` / `SearchBookings` | `leads/bookings.go` |
| Create / update with a JSON body | `leads.Create` / `leads.Update` | `leads/leads.go` |
| Action with no body (`PUT /x/{id}/action`) | `clients.Deactivate` | `clients/clients.go` |
| Body on a `DELETE` | `leads.DeleteTags` | `leads/tags.go` |

## New method on an existing domain

1. **Method**: add it to the resource file (or create `<resource>.go`) under the "Client methods" block:
   ```go
   // ListX fetches ...
   func (c *Client) ListX(ctx context.Context, id int64, req XListRequest) (*XListResponse, error) {
       var out XListResponse
       err := c.hc.Do(ctx, http.MethodGet, fmt.Sprintf("/leads/%d/x", id), req.ToQuery(), nil, &out)
       if err != nil {
           return nil, err
       }
       return &out, err
   }
   ```
2. **Types**: add the `XField` constants, request and response structs, and `NewXQuery()` if the endpoint supports search.
3. **Search methods**: check `req.Query` for errors before calling the API, as `Search` in `leads/leads.go` does. The query builder rejects reserved characters.
4. **Test**: add cases to `<domain>_test.go` and a fixture in `testdata/`. See [testing.md](testing.md).
5. **Example**: add `examples/<domain>/<name>/main.go`.
6. **Makefile**: add a `<domain>-<name>` target under `# Examples` that runs `$(RUN_EXAMPLE) ./examples/<domain>/<name>` (loads `.env`).
7. **README**: follow [updating-readme.md](updating-readme.md).
8. **Tracker**: mark the endpoint implemented in [endpoints.md](endpoints.md).
9. **Verify**: `make check`.

## New domain package

1. Create `<domain>/` with `http_client.go`, `doc.go`, the resource files, `<domain>_test.go` and `testdata/`.
2. Add a field to the top-level `Client` in `wodify.go` and build it in the constructor next to `leads.New(internalClient)`.
3. Add `test-<domain>` under `# Tests` in the Makefile.
4. Add at least one example and its Makefile target.
5. Update the README and CONTRIBUTING **Project structure** section (see [updating-readme.md](updating-readme.md)), and the layout table in [architecture.md](architecture.md).

## New sentinel error or option

- Sentinel errors: define them in `internal/`, then re-export them in the root `errors.go`.
- Options: add a `With*` func in `options.go`.
- Document both in the README (Error Handling and Configuration tables).
