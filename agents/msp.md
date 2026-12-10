---
description: Managed service provider view across customer accounts.
---

# MSP

## Scope

Customers and the status of their monitors. Coverage groups: MSP, Business Units. Read-only.

## Commands

```sh
s247cli msp customers [--name <part>]
s247cli msp counts
s247cli msp status --status down
s247cli msp monitors --customer <part> --status down,trouble
```

## Key concepts

- `s247cli explain msp_customer`, `s247cli explain msp_monitor_status`.
- Needs the scope `Site24x7.Msp.Read`, which the default login lacks. On exit 3, ask the user to log
  in again with `s247cli auth login --scopes ...` including it.

## Pitfalls

- An account that is not an MSP gets an authorization error (exit 3).
- Calls on behalf of one customer are not supported.

## API-only or blocked

Per-MSP profiles, templates and audit, and Business Units (`Bu.Read`): `s247cli api <path>`.
`msp/integration` is refused (secrets). Assigning a technician is a write and not available.
