# Authentication

Auth is Zoho OAuth 2.0 today. The flow matters more than the details: Zoho's internal auth is
expected to replace it, so commands never touch OAuth directly.

## The AuthProvider interface

`internal/auth/provider.go` defines `auth.Provider`. Commands in `internal/cli` use only this
(`app.provider()`); a test (`TestCommandsUseOnlyTheProviderInterface`) fails if a command file names
the Zoho implementation or a token store. Only `root.go` builds the provider.

| Method | Purpose |
|---|---|
| `Login(ctx, LoginRequest) (*Token, error)` | Run the interactive flow and store the token. Request: DC, client ID/file overrides, scopes, port, device/no-browser, timeout, progress callback |
| `Current() (*Token, string, error)` | Stored credential without refreshing, and where it came from. `ErrNotLoggedIn` if none |
| `Token(ctx, force) (*Token, error)` | A usable credential; refreshes and stores when near expiry. `force` after a 401 |
| `Refresh(ctx) (*Token, error)` | Renew now. `ErrNotRefreshable` for externally supplied tokens (`S247_ACCESS_TOKEN`) |
| `Logout(ctx, LogoutRequest) (LogoutResult, error)` | Revoke remotely (unless `LocalOnly`) and delete locally. A failed revoke is reported, not fatal |
| `StoreName() string` | Where credentials live, for `auth status` |

Rules for implementations: never print or log tokens; return `auth.ErrNotLoggedIn` when logged out.
`auth.ZohoProvider` is the Zoho OAuth implementation (browser + PKCE, device flow, keyring or file store).

The write login (`auth login --write`) is a second provider from `app.writeProvider()`: the same
Zoho provider with the store key `<profile>#write` and `S247_WRITE_ACCESS_TOKEN` as its only env
token. Profile names may not contain `#`, so the read provider can never load it. Tests inject one
through `Deps.WriteProvider`; a custom read provider without a write login gets a stub that is
never logged in.

To swap providers: implement `auth.Provider`, then build it in `app.provider()` in `internal/cli/root.go`
(tests inject one through `Deps.Provider`). Nothing else changes.

## Client file

`auth login --client-file <path>` reads the OAuth client from a JSON file:

```json
{"client_id": "<client id>", "client_secret": "<client secret>"}
```

`client_secret` is optional (public clients). **The format is assumed**: Zoho's API Console shows the
two values on screen and Zoho's OAuth docs name the parameters `client_id` and `client_secret`, but no
downloadable JSON layout is documented. If the console's download uses other keys, rename them or
extend `auth.ClientFile`.

Where the file comes from, first match wins:

1. `--client-file <path>` (error if missing or invalid)
2. `S247_CLIENT_FILE`
3. `s247cli-client.json` in the config folder (next to `config.toml`: `<OS config dir>/s247cli`, or
   `S247_CONFIG_DIR`). Loaded automatically when present.

Precedence of values:

| Value | Order |
|---|---|
| client ID | `--client-id`, `S247_CLIENT_ID`, client file, `client_id` in config.toml, built-in default |
| client secret | `S247_CLIENT_SECRET`, client file, `client_secret` in config.toml |

The file's secret is used only when the chosen client ID equals the file's `client_id`, so a
`--client-id` for another client never sends this file's secret.

## Secrets

- The secret is read from the file when a login, refresh or revoke needs it, held in memory for that
  call, and never written to the token store, `config.toml` or output. Nothing is cached.
- Refresh and logout look for the file again (`S247_CLIENT_FILE` or the config folder). A confidential
  client therefore needs the file there, or `S247_CLIENT_SECRET`, to refresh after a login done with
  `--client-file` from elsewhere.
- Never commit a client file. `.gitignore` covers `s247cli-client*.json` and `client_secret*.json`;
  keep the file mode 0600.
