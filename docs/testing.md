# Specification conformance tests

Run `go test -race ./...` and `go vet ./...` (or `make check`). Tests load the reviewed [contracts](api/contracts.json), [wire fixtures](api/contracts/wire-cases.json), and extracted [operation catalog](api/operations.json) from disk. Expected wire examples are not generated using the client encoder.

| Requirement | Evidence checked by tests |
| --- | --- |
| UA-01, UA-02 | Separate auth/Cronet UAs, JSON negotiation, symbol table, tracking fields, stable installation across restart/denial |
| HTTP-01 | Fixed HTTPS destination and rejection of path traversal, URLs, invalid identifiers |
| HTTP-02, HTTP-04 | One attempt on denial/network failure, redirects blocked, response/challenge/transport details absent from errors |
| HTTP-03 | 5 MB API and 1 MB authentication bounds; malformed/trailing JSON and invalid UTF-8 rejected |
| AUTH-01 | Exactly one native POST followed by identity verification; exact form values and local CSRF pattern, including signed-random minimum edge |
| AUTH-02, AUTH-03 | Cookie rotation, independent identity check before saving, previous session retained on failed replacement |
| AUTH-04 | Private staging, concurrent one-use consumption, expiration, removal before network dispatch, symlink rejection |
| ENC-01 | Independent empty/string/list/nested/Unicode/cursor cases; null and non-finite numbers rejected |
| READ-01, READ-02 | Embedded/normalized member identity, retained included records and large integers, GraphQL errors/missing collections rejected |
| WRITE-01 | Concurrent dispatch across independent store instances, durable claim, replay after restart, uncertain failure never resent |
| WRITE-02 | Exact text, account ownership, TTL, and session binding |
| WRITE-03 | Messenger wire envelope, Latin-1 tracking identifier, acknowledgement type and conversation match |
| MCP-01 | All 13 tool names against fixture, credential-free schemas, disabled dispatch by default, missing setup handled safely, real compiled CLI over stdio |
| Catalog | All 587 resolved ID/name variants: 479 observed transports checked against metadata; 108 ambiguous transports rejected before dispatch |

Catalog tests check consistency with recovered metadata; they cannot prove that every method-wide variable belongs to a specific branch or that the backend accepts it. Independent golden cases provide a separate oracle for the core protocol. Private-file tests verify modes and symlink boundaries; journal tests exercise actual filesystem synchronization and OS file locks.

No live credentials are used by tests. Authentication success, endpoint authorization, service-side schemas, runtime integrity, challenges, protobuf streams, and delivery/read-back still require separate live evidence. See [progress](progress.md).
