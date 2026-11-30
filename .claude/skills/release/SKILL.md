---
name: release
description: Cut a new SDK release. Pick the semver bump from the changes since the last tag, update internal/version, commit, create an annotated vX.Y.Z tag, push it and create the GitHub release.
argument-hint: "[patch | minor | major | X.Y.Z]"
disable-model-invocation: true
---

# Release

Arguments: `$ARGUMENTS` (optional). A bump type or an exact version; if empty, recommend one.

Follow `docs/releasing.md`. It is the source of truth for semver rules and release steps.

**No Claude attribution, anywhere.** Commits, tags and release notes must not contain `Co-Authored-By` trailers, "Generated with Claude Code" lines, session links or any other mention of Claude or Anthropic. Commit as the repo's configured git user only.

## 1. Preflight (stop and report if any of these fail)

```bash
git switch main && git fetch origin --tags
git status --porcelain            # must be empty
git rev-list HEAD...origin/main   # must be empty (in sync with origin)
gh run list --branch main --limit 1 --json headSha,conclusion,workflowName  # CI green on HEAD
make lint && make test
```

## 2. Pick the version

1. Find the last tag: `git describe --tags --abbrev=0`. If there are no commits since that tag, stop: there is nothing to release.
2. Review what changed:
   ```bash
   git log --oneline <last>..HEAD
   git diff <last>..HEAD --stat
   git diff <last>..HEAD -- '*.go' ':!internal/**' ':!examples/**' ':!**/*_test.go'
   ```
3. Classify each change with the table in `docs/releasing.md`. The highest bump wins. Look hard for **breaking** changes in the public diff: removed or renamed exported identifiers, changed signatures, new methods on exported interfaces, changed documented behavior.
4. If `$ARGUMENTS` names a bump or version, check it against your classification and flag any disagreement.
5. **MAJOR:** stop. Explain the breaking changes and the `/vN` module-path requirement, and don't continue unless the user explicitly confirms and wants the module path updated as part of this release.
6. **Confirm with the user** before changing anything. Show the current → new version, the bump type and a short list of the changes that justify it.

## 3. Bump, commit, tag

1. Set `const Version = "X.Y.Z"` (no `v`) in `internal/version/version.go`.
2. `make test` (the version shows up in the User-Agent).
3. Commit only that file: `git commit -m "incremented version to X.Y.Z" -- internal/version/version.go`
4. Annotated tag: `git tag -a vX.Y.Z -m "vX.Y.Z"`

## 4. Publish (irreversible: confirm first)

Pushed tags are permanent in the Go checksum database. Ask the user for a final go-ahead, then:

```bash
git push origin main
git push origin vX.Y.Z
```

Watch the **Release check** workflow for the tag (`gh run list --workflow release-check.yml --limit 1`, then `gh run watch <id>`). If it fails, don't move or delete the tag; report it and propose a follow-up patch release.

## 5. GitHub release

Write concise release notes grouped as **Added / Fixed / Changed / Breaking** from the commits since the last tag. Include an install line (`go get github.com/andrew-hayworth22/wodify-go@vX.Y.Z`). No attribution footer. Then:

```bash
gh release create vX.Y.Z --title "vX.Y.Z" --notes-file <notes file in scratchpad>
```

## 6. Report

The new version, tag commit SHA, release URL and release-check result.
