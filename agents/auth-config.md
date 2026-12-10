---
description: Login, profiles, data centers, health check, MCP mode and the api escape hatch.
---

# Auth and configuration

## Scope

Getting and keeping a working login. Coverage group: Getting Started.

## Commands

```sh
s247cli auth status [--verify]
s247cli auth login [--dc in] [--device]       # the user runs this
s247cli auth login --write                    # separate login for write commands
s247cli auth refresh
s247cli auth logout [--write]
s247cli doctor
s247cli profiles list
s247cli version [--check]
s247cli api <path> -q key=value               # GET only
s247cli mcp                                   # local MCP server
```

## Key concepts

- `s247cli explain oauth_scope`, `s247cli explain data_center`, `s247cli explain api_plan_access`.
- Env: `S247_ACCESS_TOKEN` with `S247_DC`, `S247_CLIENT_ID`, `S247_PROFILE`, `S247_CACHE`.
- Exit 3: `auth_rejected` means log in; `access_denied` means logging in again will not help
  (check the ID, account, data center or scope).

## Pitfalls

- Never ask for, print or store tokens or client secrets.
- If login prints a `device_code` line, give the URL to the user and wait.
- `doctor` is the first stop when a call fails and the cause is unclear.

## API-only or blocked

`api` refuses `device_key`, `oauth2_providers`, `jwt`, `integration/*`, `msp/integration`
(secrets) and `monitor/poll_now`, `aws/external_id` (side effects): exit 2. Third-Party
Integrations, Email Templates, Global Parameters and Credential Profiles are api only.
