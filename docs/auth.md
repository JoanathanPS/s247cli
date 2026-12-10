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

## Refresh policy (401 and 429)

Zoho limits token refreshes (10 access tokens per 10 minutes per client, per its docs). A wrong ID
can answer 401 on every request, so refreshing on each 401 used to get the account rate limited.
The rules, for the read client (`internal/api`) and the write client (`internal/apiwrite`) alike:

- A 401 forces a refresh at most once per process. `auth.RefreshGuard` (one per profile and one for
  the write login, shared through `app.guard`) takes a lock, so parallel 401s (`investigate`) wait
  for one refresh and use its token.
- A token less than 60 seconds old is never refreshed after a 401. When the refresh is skipped the
  token source returns the rejected token, and the client fails at once without a second request.
  Age comes from `obtained_at`, or from `expires_at` minus one hour for older stored tokens.
- After a successful refresh the request is retried once.
- A failed refresh is remembered for 60 seconds, so later requests do not call Zoho again.
- Refreshes because the access token is about to expire are not limited by this; neither is
  `auth refresh`.
- HTTP 429 (Site24x7) or Zoho Accounts' "Access Denied ... too many requests" answer exits 5 with
  code `rate_limited`, and names the `Retry-After` value (seconds or date) when sent. It never
  refreshes. A Site24x7 429 with `Retry-After` is not retried; without it the short backoff stays.
  A write is never retried. A 429 from the refresh call is `rate_limited`, not an auth failure.

What a final 401 means (exit 3 for both):

| Code | When | Hint |
|---|---|---|
| `auth_rejected` | The retried request after a refresh still gets 401 and the token never worked in this process, with no `error_code` 1100. Also any 401 or 403 the client cannot classify | `run: s247cli auth login` (the write login: `auth login --write`) |
| `access_denied` | The token worked on another call, or is under a minute old (or already refreshed), or the error is `error_code` 1100 | `no access to this resource: wrong account, wrong data center, or missing scope` |

The Site24x7 message stays in `message`, so a scope hint from the API (for example the MSP scope)
is kept. Zoho refusing the refresh itself (`invalid_grant` and similar) keeps its `auth_<error>`
code with the login hint. Site24x7's docs name no rate-limit `error_code`, so only HTTP 429 counts.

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
