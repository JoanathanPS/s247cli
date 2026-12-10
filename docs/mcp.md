# s247cli as an MCP server

`s247cli mcp` runs the CLI as a local [Model Context Protocol](https://modelcontextprotocol.io)
server over stdio. A client starts it as a child process and talks JSON-RPC 2.0 on its
stdin/stdout, one message per line. No network port is opened.

Protocol: `initialize`, `ping`, `tools/list`, `tools/call`. The server answers with the
client's protocol version when it knows it (2025-11-25, 2025-06-18, 2025-03-26, 2024-11-05),
otherwise with the newest.

## What it exposes

Every read command is a tool, built from the command tree when the server starts, so new
commands show up without changes here.

- **Name:** the command path joined by `_`: `status`, `monitors_list`, `monitors_get`,
  `reports_availability`, `reports_sla_summary`, `investigate`, `explain`, `schema`, `api`.
- **Description:** the command's summary, its output shape (from `schema`) and a one-line
  definition of the ontology concept it returns (from `explain`).
- **Input schema:** positional arguments (`monitor_id`, `group_id`, ...) and the command's
  flags (`limit`, `period`, `full`, ...) with JSON types: booleans, integers, string arrays.
  Unknown inputs are refused.
- **Time windows:** for "last N days/hours up to now" pass `from=7d` (omit `to`). `period=7d`
  ends at midnight and misses today. The server `instructions` say so once, so the tool
  descriptions stay short.
- **Result:** the same compact JSON as the CLI, `{"data":...,"meta":{"count","truncated"}}`,
  as the text of the first content item. Warnings the command prints to stderr come as a
  second item.
- **Errors:** a tool result with `isError: true` and
  `{"error":{"code","message","hint"},"exit":N}`. The exit codes are the CLI's (2 usage,
  3 auth, 4 not found, 5 rate limit or temporary failure). An unknown tool name is a
  JSON-RPC error (-32602).

Tools run in-process through the same code as the CLI, in agent mode, with the stored login
(`s247cli auth login`) and the server's global flags: `s247cli mcp --profile prod --dc in`
applies that profile and data center to every call. Run `s247cli auth login` before
starting the server; the server never logs in.

Never exposed: `auth` (login, logout, status, refresh), `watch`, `completion`, `profiles`,
`version` and `mcp` itself. The flags `--yes`, `--plan-out`, `explain --export` and `--out`
are never tool inputs.

## Safety rules

1. **Reads are GET only.** Read tools use the GET-only client; `TestEveryCommandIsGETOnly`
   runs the server too.
2. **Writes are dry runs.** `maintenance_create|update|delete`,
   `automations_create|update|map` and `apply` return the plan and its `plan_hash` and send
   nothing. A second content item says `"sent":false`.
3. **Applying needs two things.** The server must be started with `--allow-writes`, and the
   call must pass `expect=<plan_hash>` from a dry run with the same arguments. The CLI then
   runs with `--yes --expect <plan_hash>`; if live state changed, it refuses with
   `plan_changed` (exit 6) and sends nothing. Without `--allow-writes`, `expect` is refused
   with `writes_disabled`. All the CLI's write rules still hold: the separate write login
   (`s247cli auth login --write`), at most 5 changes, `confirm-name` for deletes, read-back
   and `<config dir>/writes.log`.
4. **Inputs cannot become flags or paths.** Flags are passed as `--name=value` and
   positional arguments after `--`, so a value such as `--yes` stays a value. IDs still go
   through the digit check, and `api` still refuses `://`, `..` and the secret endpoints.
5. **Stdout is the protocol.** Only JSON-RPC messages are written to stdout; the startup
   line and any logs go to stderr.

## Claude Code

Add it for yourself (`--scope user`) or for a project (`--scope project`, which writes
`.mcp.json`):

```sh
claude mcp add s247 -- s247cli mcp
claude mcp add --scope project s247 -- s247cli mcp --profile prod
```

`.mcp.json` in the project root:

```json
{
  "mcpServers": {
    "s247": {
      "command": "s247cli",
      "args": ["mcp"]
    }
  }
}
```

To allow applying writes (each still needs `expect=<plan_hash>`):

```json
{
  "mcpServers": {
    "s247": {
      "command": "s247cli",
      "args": ["mcp", "--allow-writes"]
    }
  }
}
```

## Claude Desktop

Edit `claude_desktop_config.json` (macOS: `~/Library/Application Support/Claude/`,
Windows: `%APPDATA%\Claude\`) and restart the app. Use the full path to the binary, since
the app may not see your shell's `PATH`:

```json
{
  "mcpServers": {
    "s247": {
      "command": "C:\\tools\\s247cli.exe",
      "args": ["mcp", "--dc", "in"]
    }
  }
}
```

On macOS or Linux, use a path such as `/usr/local/bin/s247cli`.

Environment variables from the CLI work here too, for example `"env": {"S247_PROFILE": "prod"}`
or `S247_TOKEN_STORE=file`. Never put an access token in these files: log in with
`s247cli auth login` and let the token store hold it.

## Checking it by hand

```sh
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"status","arguments":{}}}' | s247cli mcp
```
