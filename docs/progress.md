# Build and verification status

Updated 2026-11-29. Objective: inspect the Play-installed LinkedIn Android client, document its client protocol, and implement a Go MCP with specification-based tests and agent skills.

## Delivered

- Verified the Google Play installation of `com.linkedin.android` 4.1.1276 (218400); base APK and all three splits passed apksigner v3 with the same signer.
- Indexed every declared method across all eight DEX files: 398,867 methods, 74,877 classes, and 368,041 fields, including dependencies. All method decoding completed without errors.
- Published 111 feature catalogs, 4,280 static network candidates, 387 central route constants, 884 persisted GraphQL IDs, 587 resolved ID/name variants, 14,758 generated model declarations, 101 header assignments, and nine SDUI gRPC routes.
- Published the detailed client specification, separately reviewed machine-readable contracts, independent wire fixtures, provenance, and complete compressed declaration inventories. Method-wide candidate bindings and ambiguous transports remain explicit.
- Rewrote the runtime in Go: client, native authentication, private account/device storage, single-use login staging, durable message journal, CLI, MCP server, and bundled skill installation. The previous Python runtime, tests, packaging, and distributions are archived under ignored `.local/python-prototype/`; optional APK-analysis scripts remain research tools.
- Built `bin/mcp-linkedin` 0.3.0 as a statically linked Linux x86-64 executable. Codex's registered `linkedin` command now launches this binary with `serve`; writes remain disabled.
- Updated and installed the native connection and assistant skills using Go CLI commands while checking for divergent local edits.

## Local verification

`go test -race -cover -timeout 120s -json ./...` passed **646 test cases**, including the 587 catalog variants and actual compiled CLI over MCP stdio. Root client/runtime statement coverage was 76.1%; CLI coverage was 26.4% (the subprocess tests also exercise the compiled CLI outside that package's coverage instrumentation). `go vet ./...` passed. Both skills validated. Research extractor/catalog scripts passed lint/format checks, and documentation links resolved.

The final catalog has **479 variants with an observed transport classification** and **108 with ambiguous HTTP methods**, which the SDK rejects before network dispatch. Some observed transports still have method-wide candidate variable bindings; passing local tests does not turn them into complete branch-specific schemas.

An independent MCP client launched the exact Codex-registered Go command successfully, initialized, discovered all 13 expected tools, read local connection status, and verified default write denial. The executable requires no Python package or source checkout. Local verification reports are private under `.local/`.

## Live verification boundary

No account is configured. No native password authentication, authenticated identity/profile/feed/inbox read, or message delivery has been verified against LinkedIn. Withdrawn chat credentials were not used. No message was sent.

An earlier unauthenticated GET probe returned HTTP 200 JSON and first-party cookies without an authenticated session. Further static inspection established that the flagship app generates JSESSIONID locally, so native login uses one direct POST instead of that GET fallback.

The Go HTTP implementation uses the extracted auth and Cronet UA profiles and explicitly negotiates the app's mobile debug JSON representation with `voyager-22259`. It does not reproduce Cronet's TLS behavior, Android runtime integrity, protobuf/SDUI streams, media/upload workflows, or challenge completion.

The remaining account-backed work is to connect with credentials entered privately in a local terminal, verify member identity and individual reads, resolve live schema/runtime differences, and verify a separately authorized message through read-back. The specification and Go rewrite are delivered; full live compatibility remains unverified.
