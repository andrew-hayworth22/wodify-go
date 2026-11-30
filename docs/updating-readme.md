# Updating the README

When asked to update the README, check each source below and update it to match.

## Checklist

1. **Makefile**: compare targets with the README.
   - `# Examples` → **Examples** section
   - `# Tests` → **Testing** section
   - `# Profiling` → **Profiling** section
2. **Domain methods**: for each domain package (`leads`, `clients`, …), list the methods on `*Client` across all of its `.go` files. Add or remove usage examples in that domain's README section. Copy request and response struct names and fields from the same resource file.
3. **New domain packages**: add a README section modeled on **Leads**.
   - Whenever methods are added, also update [endpoints.md](endpoints.md).
4. **Error sentinels**: `errors.go` → sentinel table in **Error Handling**.
5. **Options**: `With*` funcs in `options.go` → table in **Configuration**.
6. **CONTRIBUTING.md**:
   - Example targets changed → **Getting started**
   - New domain package → **Project structure**
   - Go version changed in `go.mod` → **Prerequisites**

## Rules

- Use exact names from the source and the Makefile.
- Remove README content only when the code it describes has been removed.
- **Do not edit the Domain Coverage table unless explicitly asked.** When you do, order rows `✅ complete`, then `🚧 in-development`, then `⏳ coming soon`. Those are the only three allowed statuses:

| Status | Meaning |
|---|---|
| `✅ complete` | Fully implemented in the SDK |
| `🚧 in-development` | Partially implemented or in progress |
| `⏳ coming soon` | Not yet implemented |
