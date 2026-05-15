# dudu

`dudu` is a `golangci-lint` v2 module plugin that reports deferred-work markers written as `TODO(...)`.

It is designed for codebases where AI agents must not hide unfinished work behind ordinary comments. A structured marker gives the next agent enough context to either implement the missing work or ask the user for explicit permission to keep the deferral for one more agent iteration.

## What It Solves

- Finds `TODO(...)` comments anywhere in Go source comments, not only on functions or declarations.
- Surfaces the marker body in the diagnostic message, so agents can read the summary directly from lint output.
- Can switch to strict discovery mode and report every `TODO`, including `TODO:`, `todo`, or malformed markers.
- Lets teams require metadata terms such as `summary:`, `reason:`, and `fix:`.
- Works with `golangci-lint` v2 through the supported Module Plugin System.

## Marker Format

Use a single structured marker:

```go
// TODO(summary: replace in-memory store; reason: waiting for storage choice; fix: implement before persistence work continues)
```

For longer notes, use a block comment:

```go
/*
TODO(summary: remove temporary parser fallback;
reason: legacy files still need migration;
fix: delete fallback after the migration command is merged)
*/
```

The default valid syntax is `TODO(<non-empty content>)`. The linter intentionally treats the body as plain text and prints it back in the diagnostic.

## Quick Install

`golangci-lint` module plugins are compiled into a custom `golangci-lint` binary. Create `.custom-gcl.yml` in the project that will run the linter:

```yaml
version: v2.12.2
name: golangci-lint-dudu
destination: ./bin

plugins:
  - module: github.com/xoka/dudu
    version: v0.1.0
```

Build the custom binary:

```bash
golangci-lint custom -v
```

Then configure the linter in `.golangci.yml`:

```yaml
version: "2"

linters:
  default: none
  enable:
    - dudu
  settings:
    custom:
      dudu:
        type: module
        description: Reports structured TODO markers left for agent follow-up.
        settings:
          mode: structured
```

Run it:

```bash
./bin/golangci-lint-dudu run ./...
```

## Local Development Install

When testing a local checkout before a release, use `path` instead of `version`:

```yaml
version: v2.12.2
name: golangci-lint-dudu
destination: ./bin

plugins:
  - module: github.com/xoka/dudu
    path: ../dudu
```

The repository also includes ready-to-copy examples:

- `.custom-gcl.example.yml`
- `.custom-gcl.local.example.yml`
- `.golangci.example.yml`

## Settings

```yaml
settings:
  mode: structured
  case-sensitive: true
  min-content-length: 1
  required-terms:
    - "summary:"
    - "reason:"
    - "fix:"
```

| Setting | Default | Description |
| --- | --- | --- |
| `mode` | `structured` | `structured` reports `TODO(...)` markers. `all` reports every `TODO` token in comments. |
| `case-sensitive` | `true` | When `false`, `todo`, `Todo`, and other ASCII case variants are matched. |
| `min-content-length` | `1` | Minimum trimmed content length inside `TODO(...)`. |
| `required-terms` | `[]` | Optional substrings that must appear inside the marker body. |

## Agent Rules

Copy this into your `AGENTS.md` or equivalent agent instructions:

```md
## Deferred Work Policy

- Run `golangci-lint` with `dudu` before finishing any Go change.
- Treat every `dudu` finding as unfinished work, not as background documentation.
- A valid deferral must use exactly `TODO(summary: <what is missing>; reason: <why it remains>; fix: <when it must be implemented>)`.
- Do not add `TODO:`, `TODO owner:`, lowercase `todo`, or any other TODO format.
- When `dudu` reports a structured TODO, either implement the missing work now or ask the user for explicit permission to keep it for this agent iteration.
- The permission must be requested every time. A previous approval does not carry over to another agent iteration.
- The request to keep a TODO must include the exact file, exact marker text, and a concrete reason why it cannot be implemented now.
- When `dudu` reports an unstructured or invalid TODO, ask the user once whether to remove it, implement it, or convert it to the required structured format.
```

## Development

```bash
go test ./...
```

The analyzer uses `go/analysis` and syntax-only loading, so it does not require type information.
