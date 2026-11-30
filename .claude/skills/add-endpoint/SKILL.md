---
name: add-endpoint
description: Add Wodify API endpoints to the SDK, either new methods on an existing domain package (leads, clients, …) or a whole new domain package (appointments, memberships, …). Use when asked to add, implement or wrap an endpoint or domain from the Wodify API spec.
argument-hint: <domain> [endpoint names | "all"]
---

# Add endpoint(s) or a domain

Arguments: `$ARGUMENTS`. The first word is the domain (e.g. `clients`, `appointments`); the rest is a list of endpoints, or `all` for every endpoint in that domain. If no endpoints are given, ask which ones before writing any code.

Conventions are in the docs; this skill is the workflow. Read these first:
- `docs/architecture.md`: package shape and naming
- `docs/adding-endpoints.md`: per-endpoint steps
- `docs/testing.md`: test conventions

## Workflow

Complete every step, and track progress with a todo list (one item per endpoint per step).

1. **Spec.** Look up each endpoint at https://docs.wodify.com: method, path, path/query params, request body, response shape and sortable/queryable fields. Take every JSON field name from the spec. If the spec can't be reached or is ambiguous, stop and ask the user. Never invent fields.

2. **Reference implementation.** Find the most similar existing method (same HTTP verb and shape: get / list / search / create / update / delete / action) in `leads/` or `clients/` and read the whole file. Match its doc comments, section banners and naming exactly.

3. **New domain only.** Scaffold from `templates/`:
   - `<domain>/http_client.go` ← `templates/http_client.go.tmpl`
   - `<domain>/doc.go` ← `templates/doc.go.tmpl`
   - Wire it into `wodify.go`: add a field on `Client` and a `<domain>.New(internalClient)` entry in `New`.
   - Makefile: add a `test-<domain>` target under `# Tests`.

4. **Code.** For each endpoint, add it to `<domain>/<resource>.go` using the layout in `templates/resource.go.tmpl`:
   - methods under the **Client methods** banner
   - the `<X>Field` type and constants, request aliases or structs, and the `New<X>ListRequest` / `New<X>SearchRequest` / `New<X>Query` constructors under **Request Types**
   - response structs under **Response Types**
   - entity types shared across domains go in `models/`, not the domain package
   - search methods must check `req.Query.Err()` before calling the API
   - return `nil, err` on error

5. **Tests.** Add a fixture `testdata/<resource>[_<variant>].json` that matches the spec's example response. Then add cases to the domain's table-driven test (see `templates/test_cases.go.tmpl`) covering:
   - success, including the expected pagination, sort, query and body
   - API error → `err != nil` and `resp == nil`
   - for search methods: a query containing `|` → `errors.Is(err, wodify.ErrInvalidQuery)`

6. **Example.** Add `examples/<domain>/<name>/main.go` from `templates/example_main.go.tmpl`, and a `<domain>-<name>` target under `# Examples` in the Makefile. Use the Makefile target name in the example's `Usage:` comment.

7. **Docs.** Follow `docs/updating-readme.md`: README domain section, Examples, Testing and CONTRIBUTING project structure (for a new domain). **Do not touch the Domain Coverage table**; tell the user it may need updating.

8. **Verify.** Run:
   ```
   gofmt -l . && make lint && make test
   go build ./examples/...
   ```
   Fix every failure. Don't stop with a red build. Don't run the examples against the live API unless the user asks; they need a real `WODIFY_API_KEY`.

## Finish

Report back with: the endpoints added (method → HTTP route), the files touched, the test and lint results, and anything in the spec that was ambiguous or that you skipped.
