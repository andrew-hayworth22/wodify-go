---
name: add-endpoint
description: Add Wodify API endpoints to the SDK, either new methods on an existing domain package (leads, clients, …) or a whole new domain package (appointments, memberships, …). Use when asked to add, implement or wrap an endpoint or domain from the Wodify API spec.
argument-hint: <domain> [endpoint names | "all"]
---

# Add endpoint(s) or a domain

Arguments: `$ARGUMENTS`. The first word is the domain (e.g. `clients`, `appointments`); the rest is a list of endpoints, or `all` for every endpoint in that domain that `docs/endpoints.md` marks as not yet implemented. If no endpoints are given, ask which ones before writing any code.

Conventions are in the docs; this skill is the workflow. Read these first:
- `docs/architecture.md`: package shape and **naming rules**
- `docs/adding-endpoints.md`: per-endpoint steps and the **shape → reference method** table
- `docs/testing.md`: test and **fixture** conventions
- `docs/endpoints.md`: what's already implemented

## Workflow

Complete every step, and track progress with a todo list (one item per endpoint per step).

1. **Spec.** Page addresses on docs.wodify.com can't be guessed (e.g. `get_locations-1`), so don't try.
   - Fetch the index at `https://docs.wodify.com/reference` (a plain-text list of every endpoint, grouped by domain, with links). `https://docs.wodify.com/llms.txt` is the full docs index. `docs/endpoints.md` also links each spec page.
   - Fetch each endpoint page with `.md` appended to its URL for clean Markdown.
   - From each page record: method, path, path/query params (does it take `sort`? `q`?), request body, and the response schema. Take every JSON field name and type from the spec.
   - If the spec is unreachable or ambiguous, stop and ask the user. Never invent fields.

2. **Reference implementation.** Classify each endpoint's shape and open the method listed for it in the table in `docs/adding-endpoints.md`. Read that whole file, and match its doc comments, section banners and naming exactly.

3. **New domain only.** Scaffold from `templates/`:
   - `<domain>/http_client.go` ← `templates/http_client.go.tmpl`
   - `<domain>/doc.go` ← `templates/doc.go.tmpl`
   - `<domain>/<domain>_test.go` ← `templates/domain_test.go.tmpl`
   - Wire it into `wodify.go`: add a field on `Client` and a `<domain>.New(internalClient)` entry in `New`.
   - Makefile: add a `test-<domain>` target under `# Tests`.

4. **Code.** For each endpoint, add it to `<domain>/<resource>.go` using the layout in `templates/resource.go.tmpl`, keeping only the parts the endpoint's shape needs:
   - methods under the **Client methods** banner, named per the naming rules (spec "Get Xs" on a collection → `ListXs`)
   - the `<X>Field` type and constants (only if the endpoint takes `sort`/`q`), request aliases or structs, and the constructors under **Request Types**
   - response structs under **Response Types**
   - entity types (and their nested types) go in `models/<entity>.go`, even if only one domain uses them; `<X>ListItem` rows, request and response wrappers stay in the domain package
   - search methods must check `req.Query.Err()` before calling the API
   - return `nil, err` on error

5. **Tests.** Add a fixture `testdata/<resource>[_<variant>].json` with a realistic example of the spec's response, following the fixture rules in `docs/testing.md` (date/datetime formats in particular). Add cases from `templates/test_cases.go.tmpl` covering:
   - success, including the expected pagination, sort, query and body
   - API error → `err != nil` and `resp == nil`
   - for search methods: a query containing `|` → `errors.Is(err, wodify.ErrInvalidQuery)`

6. **Example.** Add `examples/<domain>/<name>/main.go` from `templates/example_main.go.tmpl`, and a `<domain>-<name>` target under `# Examples` in the Makefile that runs `$(RUN_EXAMPLE) ./examples/<domain>/<name>`. Use the Makefile target name in the example's `Usage:` comment.

7. **Docs.**
   - Follow `docs/updating-readme.md`: README domain section, Examples, Testing and CONTRIBUTING project structure (for a new domain). Add a new domain to the layout table in `docs/architecture.md`.
   - Mark each endpoint implemented in `docs/endpoints.md` with its SDK method.
   - **Do not touch the Domain Coverage table.** Tell the user whether `docs/endpoints.md` now shows the domain as complete.

8. **Verify.** Run `make check` (gofmt, lint, tests, build including examples). Fix every failure; don't stop with a red build. Don't run the examples against the live API unless the user asks; they need a real `WODIFY_API_KEY`.

## Finish

Report back with:
- the endpoints added (SDK method → HTTP route)
- the files touched
- the `make check` result
- anything in the spec that was ambiguous or that you skipped
- **surprises**: anything where the docs or templates were wrong, missing or misleading (a convention you had to discover, a check that failed for a reason the docs didn't warn about). For each, propose the specific doc or template fix so the next run doesn't hit it.
