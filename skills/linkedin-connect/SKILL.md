---
name: linkedin-connect
description: Connect, verify, reconnect, or remove an account for the local Android-protocol LinkedIn MCP. Use for account setup and native login failures; never request secrets in chat.
---

Use `connection_status`, `connect_account`, and `get_me` for the local LinkedIn MCP. Host prefixes vary. From a source checkout, build with `make build` and use `./bin/mcp-linkedin`; a downloaded release provides the standalone `mcp-linkedin` binary. Read the project's README for current compatibility limits.

Connection uses the Android app's native `/uas/authenticate` protocol and persisted Android headers. No browser, cookie export, or generic MCP OAuth login is needed for this local stdio server. Actual LinkedIn credentials are still required once; a Codex session does not authenticate a LinkedIn account.

For connection through MCP, have the user enter credentials privately in a local interactive terminal:

```sh
./bin/mcp-linkedin auth stage --account personal
```

Both prompts are hidden. Then call `connect_account(account="personal")`. The tool consumes one staged attempt, expires it after 15 minutes, and verifies the native session with `me` before saving it. Never enter, inspect, or transmit passwords through model-visible commands, MCP parameters, or chat. Do not read staging or session files to inspect their contents. Do not use withdrawn credentials. Report a missing local attempt as incomplete setup, not a failed LinkedIn login.

Alternatively, `./bin/mcp-linkedin auth login --account personal` prompts and performs native login directly, without staging the password. A graphical display is not required. `auth verify --account personal` verifies an existing session. Use `--replace` for direct reconnection, or `replace=true` with the MCP tool only when the user requested replacement. Failed login preserves the previous session.

The Android installation ID persists across attempts and restarts; do not rotate it or switch identities after a denial. A challenge, checkpoint, or rate limit stops the request. Native challenge completion is not implemented; report that limit instead of invoking browser login or automatically retrying.

Call `get_me` after connection and verify the member matches the intended account. Resolve ambiguous aliases before reading private data. Separate MCP connectivity, local configuration, and live endpoint results in reports.

`auth list` shows aliases. `auth remove --account ALIAS` deletes local credentials, pending login, and device state; it does not revoke LinkedIn sessions or erase the action journal. Use `--config-dir /private/path` before subcommands when the MCP uses a custom private directory.
