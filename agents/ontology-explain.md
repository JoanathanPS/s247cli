---
description: The built-in ontology: explain terms, list the command schema, check coverage.
---

# Ontology and explain

## Scope

Offline definitions of Site24x7 terms, fields and codes, and the machine-readable command list.
No login needed.

## Commands

```sh
s247cli explain availability_pct
s247cli explain status 2                      # one code of a code table
s247cli explain summary.mttr                  # a CLI output field
s247cli explain --search outage
s247cli schema                                # every command, flag, endpoint, scope
s247cli schema reports                        # one part
s247cli explain --export coverage --out docs/coverage.md
```

## Key concepts

- Each answer has definition, formula, exclusions, rounding, pitfalls and sources.
- `schema <command>` lists the terms the command returns in `terms`.
- Exports: `ossie`, `openapi`, `kb`, `catalog`, `html`, `coverage`.

## Pitfalls

- Elements marked `draft` are not human-checked; facts flagged `inferred` or `undocumented` are not
  stated by Site24x7. Say so.
- Run `explain` before interpreting a number you are unsure of.

## API-only or blocked

`docs/coverage.md` is generated; do not edit it by hand. Groups with no command are read with `s247cli api <path>`.
