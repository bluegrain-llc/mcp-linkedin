# LinkedIn Android MCP — Go

[![CI](https://github.com/bluegrain-llc/mcp-linkedin/actions/workflows/ci.yml/badge.svg)](https://github.com/bluegrain-llc/mcp-linkedin/actions/workflows/ci.yml)

A Go client, CLI, and stdio MCP built from the signed Google Play Android app **4.1.1276 (218400)**. Native authentication uses `/uas/authenticate`; no browser or Python package is required to run the server.

The [client API specification](docs/api/client-api-specification.md) is the implementation contract. The [reference index](docs/api/README.md) covers 398,867 declared methods, 387 central routes, 884 persisted GraphQL IDs, and 587 resolved ID/name variants across 111 feature catalogs. These counts describe static evidence, including dependencies. They do not establish backend availability. Unresolved bindings and transports are labeled.

Version **0.3.0** implements JSON-mode Voyager, current Messenger queries and text-message preparation/dispatch, legacy reads, native account setup, and 13 MCP tools. Account-backed login, reads, and sending remain **unverified**. Runtime integrity, challenge completion, protobuf/SDUI streams, media/upload workflows, and registry-only query contracts are not implemented.

## Build and run

Download a standalone binary from [GitHub Releases](https://github.com/bluegrain-llc/mcp-linkedin/releases) and verify its archive using the accompanying `SHA256SUMS`, or build from source below. Releases support Linux and macOS on amd64 and arm64.

Requires Go **1.25+** on Linux or macOS for building. The resulting binary needs no Go installation, Python interpreter, or source checkout to run.

```sh
make build
./bin/mcp-linkedin version
./bin/mcp-linkedin serve
```

Configure an MCP host with the absolute binary path:

```json
{
  "mcpServers": {
    "linkedin": {
      "command": "/absolute/path/mcp-linkedin/bin/mcp-linkedin",
      "args": ["serve"]
    }
  }
}
```

For Codex:

```sh
codex mcp add linkedin -- /absolute/path/mcp-linkedin/bin/mcp-linkedin serve
```

Writes are disabled by default. Add `--enable-writes` to `serve` only when sending is intended. Changing registration affects subsequent MCP server launches; an existing host session may need reconnection.

## Native account authentication

Run this in your own interactive terminal; both credential prompts are hidden:

```sh
./bin/mcp-linkedin auth login --account personal
```

For login performed by the MCP tool, first stage one private attempt locally:

```sh
./bin/mcp-linkedin auth stage --account personal
```

Then call `connect_account(account="personal")`. Staging expires after 15 minutes and is consumed once before network dispatch. Credentials never enter MCP arguments or results. Authentication requires an independent `me` identity response before session storage changes. A failed replacement leaves the previous session intact. Use `auth login --account personal --replace` or `connect_account(..., replace=true)` for an intended reconnection.

Account and device files use private directories (700) and files (600) under `${XDG_CONFIG_HOME:-~/.config}/mcp-linkedin`. `--config-dir PATH` must precede the subcommand when overriding this location.

```sh
./bin/mcp-linkedin auth list
./bin/mcp-linkedin auth verify --account personal
./bin/mcp-linkedin auth remove --account personal
```

Removal deletes local session, pending-login, and device files. It does not revoke the remote session or delete the action journal. An installation UUID persists across attempts, failed login, and process restart. The default public hardware profile comes from the inspected phone: Xiaomi 24116RACCG, Android 16 / SDK 36, build BP2A.250605.031.A3, 1080×2400, density 450. `auth login --device /path/to/device.json` accepts the fields of [Device](device.go); persist a profile for each installation. Do not rotate identities to retry a denial.

A challenge, denial, redirect, or rate limit stops requests. The client does not complete challenges or retry automatically.

## MCP tools

| Tool | Behavior |
| --- | --- |
| `connection_status` | Local aliases and capabilities; no login verification |
| `connect_account` | Consume a locally staged native login and verify identity |
| `get_me` | Verify/read the selected member identity |
| `get_profile`, `get_feed` | Profile and bounded feed reads |
| `list_messenger_conversations` | Current persisted GraphQL inbox query |
| `get_messenger_messages` | Current persisted GraphQL conversation query |
| `list_conversations`, `get_messages` | Explicitly labeled legacy messaging reads |
| `prepare_messenger_message`, `prepare_message` | Prepare exact text locally, without sending |
| `execute_action` | Dispatch one prepared action; writes must be enabled |
| `action_status` | Read durable local action state |

Select accounts explicitly. Obtain mailbox/conversation URNs from the account's own returned data, preserve opaque cursors, and inspect both `data` and `included`. Page counts are bounded to 1–50.

For a user-requested message, verify participants, prepare the final exact text, and inspect the returned account/conversation/text. Execute when existing user authorization covers it. Actions expire after 15 minutes and bind the exact payload and session. A durable claim is synchronized before network access. Successful repeats return the stored result. Interrupted or unacknowledged dispatch stays `dispatched` and is never automatically resent.

Go journals use private `actions-v1/*.json` files and cross-process locks. Earlier prototype SQLite journals are preserved and are **not** imported or resent. Native schema-1 account files remain readable. Legacy cookie-only files are accepted locally, but the CLI does not provide browser-cookie import.

## Go client API

Import `github.com/bluegrain-llc/mcp-linkedin`. [Client](client.go) provides typed workflows; [Store](storage.go) manages account state. `Protocol()`, `Routes()`, and `Operations()` expose embedded specification metadata. The CLI can print these without account access:

```sh
./bin/mcp-linkedin catalog --kind protocol
./bin/mcp-linkedin catalog --kind operations
./bin/mcp-linkedin catalog --kind routes
```

`Client.CallOperation(ctx, "queryID#queryName", variables)` dispatches cataloged GraphQL operations. Of 587 ID/name variants, 479 have an observed transport classification; 108 have ambiguous HTTP methods in merged source methods and are rejected before network access. Method-wide candidate variables are not complete per-branch schemas. Caller-supplied values must be reviewed against the evidence. The broad dispatcher is deliberately absent from MCP tools.

Authentication uses `User-Agent: ANDROID OS` plus `X-LI-User-Agent`. Ordinary API requests use the extracted Cronet UA profile. The Go transport explicitly requests the app's **mobile debug JSON** representation and sends `x-restli-symbol-table-name: voyager-22259`; the Android app normally uses protobuf. Matching request fields does not reproduce Cronet's TLS fingerprint or Android runtime integrity.

## Agent skills

```sh
./bin/mcp-linkedin skills
```

This installs bundled [linkedin-connect](skills/linkedin-connect/SKILL.md) and [linkedin-assistant](skills/linkedin-assistant/SKILL.md) under `${CODEX_HOME:-~/.codex}/skills`. `--directory PATH` changes the destination. Differing files and symlinks are refused to preserve user edits.

## Verification and research

```sh
make check
make build
```

[Testing](docs/testing.md) maps specification requirements to Go tests. Independent reviewed fixtures check UA/header profiles, native forms, exact paths, one-pass Rest.li encoding, and Messenger wire bodies. Catalog tests cover every resolved variant, including explicit unsupported cases. Additional tests cover cookie rotation, identity normalization, private storage, one-use staging, failed reconnects, write claims, restart/concurrency, and the compiled CLI over actual MCP stdio.

The tests use synthetic account data and do not authenticate to LinkedIn. [Progress](docs/progress.md) separates local verification from live compatibility. [Research instructions](research/README.md) reproduce the APK inventory; the optional offline analysis scripts use Python/androguard and are not server dependencies. APKs, decompiled code, private account state, and the previous Python prototype are excluded from distributable source/runtime assets.

## CI and releases

[GitHub Actions](https://github.com/bluegrain-llc/mcp-linkedin/actions) runs formatting, module verification, `go vet`, race-enabled contract tests, the compiled MCP stdio test, specification-manifest checks, and native builds on Linux/macOS with Go 1.25 and the latest stable Go release. It then cross-compiles all four release targets and uploads archives with SHA-256 checksums. CI uses synthetic fixtures; no LinkedIn credentials are configured.

To release, update `Version` in `server.go`, commit the change, and push a matching version tag, for example `v0.3.0`. The tag pipeline must pass the full CI matrix before publishing a GitHub Release. Tag/binary version mismatches fail packaging. Publication uses GitHub's built-in workflow token; no personal token or LinkedIn secret is required. Archives include dependency license notices. Actions are pinned to commit SHAs, and Dependabot checks Actions and Go dependencies weekly.

Run `bash scripts/release.sh` on Linux with GNU tar to create the same archives locally. Run `python3 scripts/verify_inventory.py` to check public inventory hashes and declaration counts using only Python's standard library. APKs, decompiled sources, device data, private state, and scratch files remain excluded from Git and release artifacts.
