# Adding endpoints

Check the endpoint's path, parameters and response shape in the public API spec at https://docs.wodify.com. Then copy the closest existing method in `leads/` and follow its pattern exactly.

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
6. **Makefile**: add a `<domain>-<name>` target under `# Examples`.
7. **README**: follow [updating-readme.md](updating-readme.md).

## New domain package

1. Create `<domain>/` with `http_client.go`, `doc.go`, the resource files, `<domain>_test.go` and `testdata/`.
2. Add a field to the top-level `Client` in `wodify.go` and build it in the constructor next to `leads.New(internalClient)`.
3. Add `test-<domain>` under `# Tests` in the Makefile.
4. Add at least one example and its Makefile target.
5. Update the README and CONTRIBUTING **Project structure** section. See [updating-readme.md](updating-readme.md).

## New sentinel error or option

- Sentinel errors: define them in `internal/`, then re-export them in the root `errors.go`.
- Options: add a `With*` func in `options.go`.
- Document both in the README (Error Handling and Configuration tables).
