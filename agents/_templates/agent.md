---
description: One line on what this guide covers.
---

# Area name

## Scope

What the area is, which groups of `docs/coverage.md` it covers, read-only or guarded writes.

## Commands

```sh
s247cli <group> list
s247cli <group> get <id>
```

Only commands that exist in `s247cli schema`. A test checks every `s247cli ...` line.

## Key concepts

- `s247cli explain <term>` for each term that matters.

## Pitfalls

- Windows: `--from 7d`, not `--period 7d`, for "up to now".
- Secrets and share links are left out.

## API-only or blocked

- Groups with no command: `s247cli api <path>`.
- Refused or unavailable writes.
