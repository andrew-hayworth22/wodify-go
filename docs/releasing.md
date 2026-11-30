# Versioning and releases

The SDK version is the **git tag**. Go users install a version by tag (`go get github.com/andrew-hayworth22/wodify-go@v1.2.0`), and the Go module proxy reads tags directly, so a release doesn't exist until its tag is pushed.

The `Version` constant in `internal/version/version.go` must match the tag. It is re-exported as `wodify.Version` and sent in the `User-Agent` header (`wodify-go/<Version>`).

## Semantic versioning

Tags use the form `vMAJOR.MINOR.PATCH`, following [semver](https://semver.org). Bumping a number resets everything to its right to 0 (`1.0.7` → `1.1.0`).

**Rule of thumb:** a patch fixes what exists, a minor adds something new, and a major breaks something. To decide, ask whether code written against the new version would compile and behave the same against the old one. Yes → patch. No, because it uses new API → minor. No, because old usage now breaks → major.

| Change | Bump |
|---|---|
| Fix a wrong JSON tag, retry/backoff bug or error mapping | PATCH |
| Dependency bump with no API change | PATCH |
| Docs, README, examples, tests or CI only | PATCH, or no release |
| Internal refactor with no visible change | PATCH |
| New endpoint method or domain package | MINOR |
| New `With*` option, sentinel error or `Field` constant | MINOR |
| New field on a request, response or model struct | MINOR |
| Deprecation (`// Deprecated:` comment, symbol kept) | MINOR |
| Raise the minimum Go version in `go.mod` | MINOR (Go convention) |
| Rename or remove an exported type, field, method or constant | MAJOR |
| Change an exported signature | MAJOR |
| Add a method to an exported interface | MAJOR |
| Change documented behavior for the same input (e.g. a different error) | MAJOR |

Gray areas:
- Adding struct fields breaks unkeyed struct literals, but the Go compatibility promise excludes that case, so it's still MINOR.
- A bug fix that changes behavior is a PATCH if the old behavior was never documented or intended, and MAJOR if callers could reasonably rely on it.
- Changes only to `internal/` packages are never breaking.

This SDK grows mostly by adding endpoints, so most releases should be MINOR. Batch several endpoints into each one and keep PATCH releases for fixes.

**v2 and above:** Go requires the module path to change for a new major version. Update `go.mod` to `module github.com/andrew-hayworth22/wodify-go/v2` and every import path to match. Avoid this unless it's unavoidable.

## Release steps

Run `/release [patch|minor|major|X.Y.Z]` to have Claude do this with confirmations, or follow these steps by hand.

1. On an up-to-date `main` with green CI, set `Version` in `internal/version/version.go` to the new version (without the `v` prefix):
   ```go
   const Version = "1.1.0"
   ```
2. Commit it on its own:
   ```bash
   git commit -am "incremented version to 1.1.0"
   ```
3. Create an **annotated** tag on that commit and push the commit and the tag:
   ```bash
   git tag -a v1.1.0 -m "v1.1.0"
   git push origin main
   git push origin v1.1.0
   ```
4. Optionally create a GitHub release from the tag with notes: `gh release create v1.1.0 --generate-notes`.

## Rules

- Never move or delete a pushed tag. The Go checksum database has already recorded it; publish a new patch version instead.
- The tag and the `Version` constant must always match. `.github/workflows/release-check.yml` fails on any pushed `v*` tag that doesn't match.
- Only tag commits on `main`.
- Agents must not create or push tags unless the user explicitly asks for a release.
