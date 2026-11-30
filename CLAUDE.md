# CLAUDE.md

Community Go SDK for the Wodify API (`github.com/andrew-hayworth22/wodify-go`).
The public API spec is at https://docs.wodify.com.

## Commands

- `make check`: gofmt, lint, tests and build in one command. Run it before finishing any change.
- `make test` — run all tests (`make test-<pkg>` for one package)
- `make lint` / `make lint-fix` — golangci-lint (CI runs tests and lint on every PR)
- `make <domain>-<example>` — run an example (e.g. `make leads-crud`); needs `WODIFY_API_KEY` in `.env`

## Rules

- Use exact struct, field, function and make-target names from the source. Never guess.
- Every new endpoint needs a test, an example under `examples/`, and a Makefile target.
- Do not edit the README **Domain Coverage** table unless asked.
- **Never credit Claude.** No `Co-Authored-By` trailers, "Generated with Claude Code" lines or session links in commits, PRs, tags or release notes. Claude must never appear as a contributor. `.claude/settings.json` disables attribution as well.

## Docs

Read the relevant file before starting a task:

- [docs/architecture.md](docs/architecture.md): package layout and how a request flows
- [docs/adding-endpoints.md](docs/adding-endpoints.md): adding an endpoint or a new domain package (or run the `/add-endpoint` skill)
- [docs/testing.md](docs/testing.md): test conventions, `testutil`, fixtures, CI
- [docs/endpoints.md](docs/endpoints.md): every API endpoint in the spec and the SDK method that implements it, if any
- [docs/updating-readme.md](docs/updating-readme.md): checklist for keeping README and CONTRIBUTING in sync
- [docs/releasing.md](docs/releasing.md): semver, version constant and GitHub tags (never tag without being asked; use `/release`)
