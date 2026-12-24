# openadrctl Releases

Releases are cut with the `Release` workflow (semantic versioning, annotated
tag, GitHub release with binaries for every platform). The section of the
version below, up to the `---` that ends it, is the release's notes.

## v0.10.7

**Date:** 2026-12-24
**Previous release:** v0.10.6

A dependency update. No command, flag, exit code or JSON output is added or changed.

### Changed

- Built on go-openadr v0.17.0 (was v0.16.2). From go-openadr's RELEASE.md: each client has a share of the store calls and webhook requests that were given up on and still run, and a request that returns as it is given up on no longer blocks its webhook host. `openadrctl vtn` sends webhooks with the library's own client, which ends with its context, and its memory and file stores answer long before their 10 seconds. Only when the disk of a file store does not answer does one client see a difference: its writes are answered `503` after 2 that were answered `504`, where it was after 16.
- The interop scripts default to openadr-interop v0.8.9 (OpenLEADR v0.2.9).

### Verification

- `make check`: coverage 95.4% (minimum 85%), lint 0 issues; `govulncheck`: no vulnerabilities found.
- `scripts/interop.sh` (OpenLEADR v0.2.9) and `scripts/interop301.sh` (OpenLEADR v0.1.4) of openadr-interop v0.8.9 pass.

---

## v0.10.6

**Date:** 2026-12-14
**Previous release:** v0.10.5

A dependency update. No command, flag, exit code or JSON output is added or changed.

### Changed

- Built on go-openadr v0.16.2 (was v0.16.1). From go-openadr's RELEASE.md: v0.16.2 moves its interop suite to openadr-interop v0.8.8, and the library does not change.

### Verification

- `make check`: coverage 95.4% (minimum 85%), lint 0 issues; `govulncheck`: no vulnerabilities found.

---

## v0.10.5

**Date:** 2026-12-14
**Previous release:** v0.10.4

The interop scripts move to openadr-interop v0.8.8. No command, flag, exit code or JSON output is added or changed, and the binary is built from the same code as v0.10.4.

### Changed

- `scripts/interop.sh` and `scripts/interop301.sh` default to openadr-interop v0.8.8 (were v0.8.7). Its reference images are those of v0.8.7 rebuilt under the new version: OpenLEADR v0.2.8 and v0.1.4 and the fixtures do not change.

### Verification

- `scripts/interop.sh` against OpenLEADR v0.2.8 (openadr-interop v0.8.8): 25 checks passed. `scripts/interop301.sh` against OpenLEADR v0.1.4 (openadr-interop v0.8.8): 37 checks passed.

### Documentation

- README.md names openadr-interop v0.8.8.

---

## v0.10.4

**Date:** 2026-12-14
**Previous release:** v0.10.3

A dependency update. No command, flag, exit code or JSON output is added or changed.

### Changed

- Built on go-openadr v0.16.1 (was v0.16.0). From go-openadr's RELEASE.md: v0.16.1 moves its interop suite to openadr-interop v0.8.7, and the library does not change.

### Verification

- `make check`: coverage 95.4% (minimum 85%), lint 0 issues; `govulncheck`: no vulnerabilities found.

---

## v0.10.3

**Date:** 2026-12-14
**Previous release:** v0.10.2

The interop scripts move to openadr-interop v0.8.7. No command, flag, exit code or JSON output is added or changed, and the binary is built from the same code as v0.10.2.

### Changed

- `scripts/interop.sh` and `scripts/interop301.sh` default to openadr-interop v0.8.7 (were v0.8.2). Its reference images are those of v0.8.2 rebuilt under new versions: OpenLEADR v0.2.8 and v0.1.4 and the fixtures do not change.

### Verification

- `scripts/interop.sh` against OpenLEADR v0.2.8 (openadr-interop v0.8.7): 25 checks passed. `scripts/interop301.sh` against OpenLEADR v0.1.4 (openadr-interop v0.8.7): 37 checks passed.

### Documentation

- README.md names openadr-interop v0.8.7.

---

## v0.10.2

**Date:** 2026-12-13
**Previous release:** v0.10.1

A dependency update. No command, flag, exit code or JSON output is added or changed.

### Changed

- Built on go-openadr v0.16.0 (was v0.14.0), through v0.15.0. What changes underneath, from go-openadr's RELEASE.md:
  - v0.15.0 adds a token source for the MQTT broker's login (`mqtt.Broker.Tokens`). `listen --via mqtt` keeps its own renewal of the client's token, which works as before.
  - v0.16.0 (policy 1.11, OBS-R03) delivers the connect and disconnect reports of the MQTT and WebSocket subscribers on a goroutine of their own, apart from the log entries. `listen` reads both through one locked state that its loop polls, so what it prints and the exit codes it ends with are unchanged.

### Verification

- `make check`: coverage 95.4% (minimum 85%), lint 0 issues; `govulncheck`: no vulnerabilities found.
- `scripts/interop.sh` against OpenLEADR (openadr-interop v0.8.2): 25 checks passed. `scripts/interop301.sh` against OpenLEADR v0.1.4 (openadr-interop v0.8.2): 37 checks passed.

---

## v0.10.1

**Date:** 2026-12-06
**Previous release:** v0.10.0

A dependency update. No command, flag, exit code or JSON output is added or changed.

### Changed

- Built on go-openadr v0.14.0 (was v0.13.0). What `vtn start` does differently, from go-openadr v0.14.0 (its RELEASE.md has the details):
  - The callbacks of a subscription with webhooks are checked within 10 seconds together, where a subscription could take up to 40 seconds. A subscription whose callbacks have not all answered by then is answered `503` and not stored; the client commands report it as `unavailable` (exit 6).
  - The token validation and the `--rate` limit are decided within 10 seconds, or the request is answered `503`. Those of `vtn start` decide long before.

### Documentation

- docs/server-config.md: the callbacks of a subscription are checked within 10 seconds, and a subscription whose callbacks have not all answered by then is answered `503`.

### Verification

- `make check`; `govulncheck ./...`: no vulnerabilities found.

---

## v0.10.0

**Date:** 2026-12-05
**Previous release:** v0.9.5

A create, update or delete whose outcome is not known now says so. This changes one exit code, for some answers to commands that change the VTN. Reads are unchanged.

### Breaking

- **`outcome_unknown` (exit 5) for every create, update or delete whose outcome is not known.**
  - Covered: a `500`, `502`, `504` or other 5xx except `501` and `503`, and a connection lost after the request was sent. Before, these were `unavailable` or `server_error` (exit 6), or `transport_connect_failed` (exit 4).
  - The VTN may have carried out such a request. go-openadr documents a 5xx as "may or may not have been carried out" (`openadr.ErrServer`), and a `503` as not carried out. Its client treats a request as possibly carried out unless the connection was never made.
  - `outcome_unknown` already covered a write with no answer in time. It now covers every case of this kind, and `openadr` keeps the status and problem of an answer.
  - Unchanged:
    - a `503` (`unavailable`, exit 6);
    - a `501` (`not_implemented`, exit 6);
    - a connection that was never made (exit 4);
    - every read, including the read an update makes first (`unavailable` or `server_error`, exit 6; `transport_connect_failed`, exit 4).
  - A write whose connection timed out before it was made is now `request_timeout`, not `outcome_unknown`. Both exit 5.
  - Who notices: scripts that send a create, update or delete again when it exits 6, or 4, with these answers. A create sent again after a `504` can make a second object. Get or list first, as for exit 5 before.

### Tests

- `internal/conn`: `TestClassifyOutcomeByMethod`, a table of GET, POST, PUT and DELETE against 500, 502, 503, 504, 501, 409, 429, a connection lost or reset, a connection refused and timeouts, with and without a command that changes the VTN. `TestOutcomeUnknownKeepsTheAnswer` covers the status, the problem and the message.
- `cmd`: `TestOutcomeUnknownByCommand` runs `programs create`, `update`, `delete`, `get` and `list` against a VTN that answers 500, 502, 503 or 504, or ends the connection, and checks the exit code and `error.code`.

### Documentation

- docs/exitcodes.md: exit 5 and `outcome_unknown`, `unavailable` and `server_error` for commands that change the VTN, and "Commands that change the VTN". README.md (the FAQ on a create that timed out) and docs/server-config.md (a `504` to a write).

### Verification

- `make check`.

---

## v0.9.5

**Date:** 2026-12-05
**Previous release:** v0.9.4

A dependency update. No command, flag, exit code or JSON output is added or changed.

### Security

- Built on go-openadr v0.13.0 (was v0.11.0). go-openadr v0.12.0 fixes three advisories in the VTN that `vtn start` runs; go-openadr v0.11.0 and earlier are affected:
  - [GHSA-2p4m-p7q3-4g39](https://github.com/otfabric/go-openadr/security/advisories/GHSA-2p4m-p7q3-4g39) (medium): one client can stop or delay notifications to every other subscriber.
  - [GHSA-6m3c-jfhw-4c76](https://github.com/otfabric/go-openadr/security/advisories/GHSA-6m3c-jfhw-4c76) (medium): a store write that takes time holds other clients' writes.
  - [GHSA-mpr2-823x-gh7w](https://github.com/otfabric/go-openadr/security/advisories/GHSA-mpr2-823x-gh7w) (low): notifications of two writes to one object can reach subscribers in reverse order.

### Changed

- `vtn start`, from go-openadr v0.12.0 (its RELEASE.md has the details):
  - A write that waits for another write of the same object is answered `503` after 5 seconds, where it waited until a second before its request's minute ended. At most 16 writes wait for one object; one more is answered `503` at once.
  - A write whose store has not answered within 10 seconds is answered `504`, and may still take effect. The memory and file stores of `vtn start` answer long before.
  - A write is answered before its notifications are sent. They follow on the VTN's own goroutines, in the order of the writes of each object, and one client's notifications no longer hold up another's.
  - Stopping no longer waits without bound for the VTN's outbox and WebSockets: it gives up on them after 5 seconds.
- `vtn start`, from go-openadr v0.13.0: webhook notifications are posted by 8 workers, where there were 4. `vtn start` does not set the number, so it takes go-openadr's default; one client's webhooks still have one worker at a time.
- The client commands report a `502`, `503` or `504` as `unavailable` (exit 6), as before, and `--retries` never sends a create answered `504` again: the VTN may have created the object.

### Documentation

- docs/server-config.md: how long a write waits for another, the `504` of a store that does not answer, and that notifications follow the answer. docs/exitcodes.md: `unavailable` is 502, 503 or 504.

### Verification

- `make check`; `govulncheck ./...`: no vulnerabilities found.

---

## v0.9.4

**Date:** 2026-12-04
**Previous release:** v0.9.3

A dependency update. No command, flag, exit code or JSON output is added or changed.

### Changed

- Built on go-openadr v0.11.0 (was v0.10.0), with its reliability fixes (go-openadr RELEASE.md, v0.11.0, which also holds the changes of v0.10.1). Among them, the VTN no longer holds one server-wide lock across every store write: a write reserves only what it reads and writes, so writes of different objects are stored at the same time. Its `### Breaking` entries concern an application's own `storage.Store`, which openadrctl does not have: `vtn start` uses go-openadr's memory and file stores, which are safe for concurrent use and implement the new `storage.Conditional`.
- `vtn start`: a write that needs what another write is changing (an update or delete of the same object, a resource of the same ven, a subscription of the same client) waits for it. One that has waited until a second before its minute ends is now answered `503` and has no effect (`unavailable`, exit 6, for the client commands; `--retries` sends it again). Before, it waited until the other write ended or the client went away. The request's context now ends a tenth of the request's limit, a second at most, before that limit, so that the answer still reaches the client (docs/server-config.md).

### Tests

- `TestWriteThatWaitsIsAnsweredWithinItsLimit` (`cmd/vtn`): while one update of a program is held in the store, a second update of it through the handler of `vtn start` is answered 503 within the request's limit. With the previous handler it got no answer until the client gave up. `TestRequestContextEndsBeforeItsLimit` checks the deadline of the request's context.

### Verification

- `make check`; `govulncheck ./...`: no vulnerabilities found.

---

## v0.9.3

**Date:** 2026-11-30
**Previous release:** v0.9.2

No command, flag, exit code or JSON output is added or changed.

### Changed

- Built on go-openadr v0.10.0 (was v0.9.1) (go-openadr RELEASE.md, v0.10.0). Its new decision points and facts (`server.Config.Authorizer`, `OnAuthorization`, `OnRequestDone`, `webhook.Handler.Authorize` and `OnNotification`, `auth.IssuerConfig.OnToken`) are not set by `vtn start` or `listen`, so the VTN and the webhook listener allow and answer as with v0.9.2.
- `vtn start`: a request whose token is accepted after the client went away is answered 503 and has no effect, where it could take effect late before. The records of `--log-requests`, notifications and sockets are the same; go-openadr now calls the VTN's `Metrics` on a goroutine of its own while the request waits, one goroutine per call.
- The release workflow uses otfabric/.github `go-binary-release.yml` v3.9.0, which refuses draft release notes.

---

## v0.9.2

**Date:** 2026-11-29
**Previous release:** v0.9.1

No command or flag is added or changed.

### Changed

- Built on go-openadr v0.9.1 (was v0.9.0) (go-openadr RELEASE.md, v0.9.1). Its fix makes `Duration.TimeDuration` exact past 2^53 ns; openadrctl does not call `TimeDuration` or `AddTo`, so nothing changes in the tool's output.

---

## v0.9.1

**Date:** 2026-11-16
**Previous release:** v0.9.0

No command or flag is added or changed.

### Changed

- Built on go-openadr v0.9.0 (was v0.8.0) (go-openadr RELEASE.md, v0.9.0). Its `### Breaking` entry concerns a `Close` of `webhook.Sender` or `mqtt.Publisher` called from their own callbacks, which openadrctl does not make; the new `webhook.Handler.Logger` and `mqtt.LateAckMetrics` are not used, so nothing changes in the tool's output.

---

## v0.9.0

**Date:** 2026-11-15
**Previous release:** v0.8.0

Bounds the searches of the client commands and the requests of `vtn start`, ends `listen --via mqtt` on a refused login, writes text records one line each, and limits wrong publisher passwords at `POST /auth/mqtt`. Still built on go-openadr v0.8.0.

### Breaking

- **`--max-objects` defaults to 100000** on every `list` and on `events watch`: a search that returned more objects in v0.8.0 now ends with exit 6 (`invalid_response`), with a message to narrow the search. To keep the old handling, give `--max-objects 0`; the bound of every search under Changed still applies.
- **`vtn start --mqtt-client-auth token`: after 10 wrong passwords within a minute for the VTN's `--mqtt-username`, `POST /auth/mqtt` answers that user name 429 for a minute**, with `Retry-After`, also with the right password, summed up in one `log` record a minute at most. The clients' tokens are answered as before. While it lasts the broker refuses the VTN's own login, and the VTN publishes once it is let in again. There is no option for the old handling; give the publisher a long random password (`openssl rand -hex 32`).
- **`listen --via mqtt`: a login the broker refuses ends the command with exit 4** (`transport_connect_failed`). At the start this happens at once instead of after `--timeout`. After a reconnect (with the client's token: after one more login with a new token) it ends the command, where v0.8.0 went on without a connection until `--duration` or an interrupt, and then exited 0. A script that relied on that exit 0 sees exit 4 now; there is no option for the old handling.

### Added

- `--max-objects` on every `list` and on `events watch`: a search that returns more objects than that ends the command with exit 6 (`invalid_response`). The default is under Breaking.
- `vtn start`: `OPENADRCTL_VTN_MQTT_AUTH_SECRET`, with `--mqtt-client-auth token`. When it is set, `POST /auth/mqtt` answers only a request that carries it as its bearer token, as the broker's HTTP authenticator is configured to send it (`Authorization: Bearer <secret>`); any other request is answered 401 before its body is read, and these are summed up in one `log` record a minute at most. Without it nothing changes. docs/server-config.md shows the EMQX header.

### Changed

- A search of the client commands (every `list` without `--limit`, and each search of `events watch`) keeps at most 1000000 objects, and at most 1 GiB of them as JSON. One past either ends the command with exit 6 (`invalid_response`), with a message to narrow the search; before, a search went on for as long as the VTN sent full pages.
- `vtn start`: a request head holds at most 64 KiB (a larger one is answered 431; it still has 5 seconds to arrive), a request has a minute to arrive and be answered, and a connection without a request is closed after two minutes. An open WebSocket is not bound by these. Stopping still waits 5 seconds for the requests in progress, and then closes their connections, with a `log` record at `warn`.
- `listen`: a WebSocket or broker connection that is lost is a `warning:` line on stderr, and `listening: ... again` says when it is back; the subscribers report what they log at warning level there. With `--via mqtt` and the client's token as the password, the login after a reconnect uses a new token once the one it had is near its expiry, or when the broker refuses it.
- The text records of `listen` and `events watch`, and the text of `notifiers`, `topics` and `ping`, are one line per record: what the VTN or the broker sent in them is escaped as in error messages (`\n`, `\x1b`, ...). `--format json` is unchanged.
- `--debug` writes each cause of an error on one `cause:` line, escaped as the message is, and cut after 1024 bytes.
- The token client accepts `expires_in` as a string of digits, as the v0.8.0 notes said; another string is refused (`expires_in "..." is not a number of seconds`). An answer of the token endpoint that is not a token response is reported as such, no longer as an answer without an access_token. A JSON number too large for a float64 is taken as the longest lifetime, as 1e300 was.
- README.md and docs/exitcodes.md no longer count `discover` among the commands that write a record per event: it writes one result.

### Tests

- `TestDiscover` browses the real network, and skips where `discover` cannot use multicast (exit 4); `OPENADRCTL_REQUIRE_MULTICAST=1` makes that a failure. A new `multicast` job of `ci.yml` sets it. `TestDiscoverResult` checks the result without the network.

---

## v0.8.0

**Date:** 2026-11-15
**Previous release:** v0.7.3

No command or flag is added or changed.

### Changed

- Built on go-openadr v0.8.0 (was v0.7.3) (go-openadr RELEASE.md, v0.8.0). For the tool this means:
  - `vtn start`: an update of a ven or resource by a VEN applies to the object as stored when its body has arrived, so it no longer restores what Business Logic changed meanwhile. For `PUT`, a body error (400, 413, 415) is answered before a 404 of the ID in the path.
  - `vtn start --anonymous`: a request with a present but empty `Authorization` header is answered 401; only a request without the header is anonymous.
  - `vtn start` with `--webhooks` or `--insecure-webhooks`: each callback host has one request on its way at a time and the hosts take turns, so a slow callback holds up only its own notifications. Notifications to one callback URL keep their order; across URLs they may arrive in another order than they were sent. The webhook client refuses more special-purpose address ranges unless `--insecure-webhooks` is given.
  - `vtn start --store` with webhooks: at most 10000 notifications or 64 MiB wait per client to be sent; one past either is not recorded and a warning is logged. A recorded notification is sent with the subscription's current token, and given up once the subscription no longer names its callback URL.
  - `vtn start`: answers about subscriptions are never compressed. A store file that holds a subscription whose program was deleted opens again.
  - The client commands read `Retry-After` as whole seconds or an HTTP date only (a value such as `1.5` is ignored), and accept a token endpoint that sends `expires_in` as a string of digits.
  - The commands that use a WebSocket answer a close with the peer's own code; a close frame that is not well formed ends the stream with an error.
  - `discover` reads only answers from hosts on the link, keeps at most 64 VTNs, and bounds the names it reads.
  - A notification whose 3.1.0 `operation` is not `CREATE`, `READ`, `UPDATE` or `DELETE`, or whose object names another `objectType`, and JSON with an unpaired surrogate escape are refused.
- docs/server-config.md describes the empty `Authorization` header, the order of webhook deliveries and the bound on waiting notifications.

---

## v0.7.3

**Date:** 2026-11-14
**Previous release:** v0.7.2

No command or flag is added or changed.

### Changed

- Built on go-openadr v0.7.3 (was v0.7.2) (go-openadr RELEASE.md, v0.7.3). For the tool this means:
  - A program, event or report whose duration has no ISO 8601 form (seconds that are not a finite number, or a negative component) is refused when it is validated, before it is sent.
  - The commands that subscribe to notifications, over MQTT or a WebSocket, and those that send webhooks end cleanly when they are stopped from several places at once, and application code the library calls that does not return normally is logged with its stack while the command goes on.

---

## v0.7.2

**Date:** 2026-11-13
**Previous release:** v0.7.1

### Changed

- Built on go-openadr v0.7.2 (was v0.7.1), whose interop suite pins openadr-interop v0.8.2 and the latest MQTT brokers; the library does not change. `openadrctl` code is unchanged.
- `scripts/interop.sh` and `scripts/interop301.sh` default to openadr-interop v0.8.2 (were v0.6.3). Both pass against it: 25 checks against OpenLEADR v0.2.8, and 37 with `--spec 3.0.1` against OpenLEADR v0.1.4.

---

## v0.7.1

**Date:** 2026-11-12
**Previous release:** v0.7.0

### Changed

- Built on go-openadr v0.7.1 (was v0.7.0), whose interop suite pins openadr-interop v0.8.1; the library does not change. `openadrctl` code is unchanged.

---

## v0.7.0

**Date:** 2026-11-08
**Previous release:** v0.6.1

### Changed

- Built on go-openadr v0.7.0, whose VTN and token issuer were checked against recorded exchanges with OpenLEADR, cB-Sigma and ElaadNL.
- `vtn`: a request body declared as anything other than JSON (for example `text/plain` or a form) is refused with 415; it used to be read as JSON. A body without a Content-Type is still read as JSON.
- `vtn`: every 401 from the token endpoint carries `WWW-Authenticate: Basic realm="openadr"`, also when the client sent its credentials in the form.

---

## v0.6.1

**Date:** 2026-11-08
**Previous release:** v0.6.0

### Changed

- Release binaries are built with the latest Go 1.26 patch release; v0.6.0 was built with go1.26.8.
- Requires Go 1.26.0 or later (was 1.26.8), the organisation floor; nothing needed the higher one.

---

## v0.6.0

**Date:** 2026-11-07
**Previous release:** v0.5.2

### Added

- `version --json` (also `OPENADRCTL_FORMAT=json`): the build information as one JSON object, keys `name`, `version`, `tag`, `commit`, `built`, `libraries`, `go`, `platform`, always present and in this order.
- Shell completion completes the value of every flag that takes one: `--spec` (3.1.0, 3.0.1), `--via`, `--mqtt-client-auth`, `--object`, `--operation`, `--at` and `--start` (`now`), the URL schemes of `--url`, `--token-url`, `--public-url`, `--callback-url`, `--broker` and `--mqtt`, `--child` (`resource:`, `group:`), PEM files for `--ca`, `--cert`, `--key`, `--mqtt-ca`, `--tls-cert` and `--tls-key`; the topic sets of `topics`, JSON files for the file arguments of `validate` and `timeline`; numbers, durations, IDs and names no longer complete file names.

### Changed

- **Breaking for scripts that read `version`:** `version` prints one line, `openadrctl 0.6.0 (tag v0.6.0, commit <sha>, built <date>, go-openadr 0.6.0, go1.26.10, linux/amd64)`, instead of a block of `version:`, `tag:`, `commit:`, `build date:`, `openadr:`, `go version:` and `platform:` lines. The OpenADR revisions are no longer listed there (they are in the README); go-openadr's version is. The version has no leading `v`. A development build reports `dev` and the commit from the Go VCS stamp (`-dirty` for a modified tree); `go install …@vX.Y.Z` reports that version.
- `make build` stamps a version and tag only when HEAD is a tag (a build off a tag reports `dev`), and the full commit SHA.

---

## v0.5.2

**Date:** 2026-11-07
**Previous release:** v0.5.1

### Fixed

- The help of the event commands said "a event" (`Create a event`, `Read a event`, `Delete a event`, `Change a event`); it now says "an event".

### Documentation

- `docs/commands.md`: a reference of every command and its flags (docsync).

---

## v0.5.1

**Date:** 2026-11-05
**Previous release:** v0.5.0

### Fixed

- `--value` and `--attribute` take a number only when it is written in decimal, as JSON writes numbers.
  - `0x1p3` was sent as the number 8; `0x1p3`, `1_000`, `Inf` and `NaN` are now sent as text, which OpenADR allows a value to be. `Inf` and `NaN` used to be refused as an invalid object (exit 3).
  - A decimal too large for a number, such as `1e400`, was sent as the text "1e400". It is now refused with exit 3 `invalid_input`. Before, it exited 0.
  - The same rules hold for each part of an `x:y` point.

---

## v0.5.0

**Date:** 2026-11-05
**Previous release:** v0.4.2

### Summary

Hardening after a SAST review: openadrctl no longer trusts what a VTN, a token endpoint, a broker, a webhook sender or an input file sends it. Built on go-openadr v0.6.0. A few failures now exit with a different code; they are listed below.

### Exit codes

| Case | Old | New | JSON error code |
|---|---|---|---|
| `--token-url` that is not http or https | 4 | 3 | `invalid_url` |
| `listen --via mqtt`: the VTN announces a broker that is not an MQTT URL, or no topics for a set | 3 | 6 | `invalid_response` |
| A token with characters a bearer token does not have | 0 or 4 | 6 | `invalid_response` |
| More than 10 redirects | 4 | 6 | `invalid_response` |
| A token endpoint or `GET /auth/server` that redirects to another origin | followed | 6 | `token_refused` or `http_error`, with the 3xx status |

These cases are new, all exit 6 `invalid_response`:
- a discovered token URL that is not http or https;
- a subscription created without a usable ID;
- a plain `mqtt://` broker announced by an https VTN when the client logs in with a token.

These cases are new, all exit 3:
- input over 16 MiB: an object file or stdin, `--csv`, a token, secret or password file, or a CA bundle (`invalid_input`);
- a seed over 16 MiB (`invalid_config`);
- a certificate or key over 16 MiB (`invalid_certificate`);
- `vtn start --rate` NaN or Inf;
- negative ISO 8601 durations for `--interval` and `--duration`;
- NaN or Inf in a float environment variable.

See [docs/exitcodes.md](docs/exitcodes.md).

### Fixed

- **Credentials:**
  - A token request no longer follows a redirect to another origin, so the client secret is not sent there.
  - Passwords in URLs are shown as `xxxxx` in output, errors and progress lines.
  - `listen --via mqtt` no longer sends the client's token over plain MQTT for an https VTN. `--broker` still overrides this.
- **Hostile tokens and answers:**
  - A bearer token with control characters or spaces is refused; it is no longer printed or put in a header.
  - A huge `expires_in` is capped at 100 years, and a negative one is dropped.
  - A token answer is read up to 1 MiB.
  - Response heads are limited to `--timeout` and 1 MiB.
- **Terminal output:** control characters, bidirectional overrides and invalid UTF-8 from a VTN, a file or a notification are printed as escapes in text and table output and in `error:` lines. Error messages are cut at 1024 bytes. JSON output keeps the original text.
- **`listen` and `events watch`:**
  - The `listen --via webhook` server has read, write and idle timeouts and a 64 KiB header limit, so a sender that never finishes cannot hold a connection open.
  - No records are written after a stream ends.
  - `events watch` stops its poll when it ends.
- **Files:**
  - Every file the user names, and stdin, is read up to 16 MiB. A device or FIFO without end is refused rather than read without limit.
  - `vtn generate-config --output --force` now replaces the file with a new one of mode 0600, as it already did without `--force`; it no longer writes through a symbolic link at that path. The seed holds client secrets.

### Changed

- Go 1.26 code (`go fix`).
- CI workflows otfabric/.github v3.3.1.
- Interop scripts default to openadr-interop v0.6.3.
- New fuzz targets: flag values, environment loading and output escaping.

---

## v0.4.2

**Date:** 2026-10-31
**Previous release:** v0.4.1

### Changed

- Test only: the broker helper no longer hangs in a mochi 2.7.9 deadlock at shutdown.

---

## v0.4.1

**Date:** 2026-10-31
**Previous release:** v0.4.0

### Changed

- `make build` writes to `bin/`, no longer the repository root. Fuzz targets and a coverage floor added.
- Built on go-openadr v0.5.1.

---

## v0.4.0

**Date:** 2026-10-30
**Previous release:** v0.3.0

### Summary

**Breaking for scripts:** the exit codes follow the OT Fabric organisation table (ADR-0006 of otfabric/engineering). Nothing else changes in the commands.

### Exit codes

| Case | Old | New | JSON error |
|---|---|---|---|
| `context_canceled` (interrupted before a result) | 10 | 130 | kind `interrupted`, was `internal` |

Every other exit code is unchanged. See [docs/exitcodes.md](docs/exitcodes.md).

### Environment

`OPENADRCTL_FORMAT` is now the canonical name of the format variable; `OPENADRCTL_OUTPUT_FORMAT` stays accepted, and `OPENADRCTL_FORMAT` wins when both are set.

---

## v0.3.0

**Date:** 2026-10-29  
**Previous release:** v0.2.0

### Summary

OpenADR 3.0.1, as a VEN and as Business Logic: `--spec 3.0.1` talks to a VTN
of the earlier revision, on go-openadr v0.5.0. `scripts/interop301.sh` runs it
against OpenLEADR v0.1.4, the last OpenLEADR for OpenADR 3.0.

### Added

- **`--spec 3.0.1`** (or `OPENADRCTL_SPEC`) on every client command, `ping`,
  `token` and `validate`. With it:
  - `--target` is `TYPE=value` (`--target GROUP=group-a`), as 3.0.1 targets
    have a type; a search names targets of one type, and targets without a
    type exit 3;
  - the token comes from `/auth/token` of the VTN unless `--token-url` says
    otherwise, as 3.0.1 has no `GET /auth/server`;
  - resources are reached through their VEN: `--ven` on `resources list`,
    `get`, `update` and `delete`;
  - a report names its program, read from its event;
  - objects are read and written as the JSON of 3.0.1 (`--format json`,
    `--file`, `validate`); its program properties (`programLongName`,
    `country`, …) are shown as the attributes 3.1.0 made them (`COUNTRY`);
  - `listen` takes `--via webhook` with `--program` only;
  - `notifiers`, `topics` and resource groups exit 3 with the new code
    **`not_in_revision`**, without sending anything, and `ping` skips its
    `notifiers` step.
- **`scripts/interop301.sh`:** openadrctl with `--spec 3.0.1` against the
  OpenLEADR v0.1.4 VTN of openadr-interop (`openleadr301`).

### Changed

- go-openadr v0.5.0. `version` says `openadr: 3.1.0, and 3.0.1 as a client`.
- `resources get` and `delete` take `--ven` with 3.1.0 too, where it is not
  needed and not sent.
- `make lint-ci` runs with golangci-lint v2, which has no `--out-format`.

### Verification

- `make check` (coverage 90 %), and the race tests on Linux with Go 1.26.
- A new test drives a 3.0.1 VTN double: the token from `/auth/token`, typed
  targets in searches, objects and `--dry-run`, resources through `--ven`,
  `not_in_revision` with nothing sent, `listen` refused but by webhook with a
  program, and `validate --spec 3.0.1`.
- `scripts/interop301.sh` against OpenLEADR v0.1.4 (openadr-interop v0.5.0):
  37 checks passed.
- `scripts/interop.sh` against OpenLEADR v0.2.7 (openadr-interop v0.5.0):
  25 checks passed.

### Known limitations

- **3.0.1 as a client only:** `vtn start` serves 3.1.0.
- With `--spec 3.0.1`, an event's `--duration` and `events list --active`
  exit 3: 3.0.1 has neither.
- **OpenLEADR v0.1.4**, found by `scripts/interop301.sh`: a search for
  `VEN_NAME` targets finds no program (it keeps those targets apart, to
  decide who sees a program), and a VEN cannot delete its report (403; it
  lets only Business Logic, against the specification, and openadrctl's
  Business Logic has no report delete). It serves no subscriptions, so
  `listen` has nothing to subscribe to there.

---

## v0.2.0

**Date:** 2026-10-29  
**Previous release:** v0.1.0

### Summary

MQTT logins by token, tested on a broker that checks them: `vtn start
--mqtt-client-auth token` has clients log in to the broker with their OAuth2
token, and serves `POST /auth/mqtt` for the broker's HTTP authenticator to
check it. `scripts/mqtt-token.sh` runs it on EMQX 6.3.1. Webhook delivery
from OpenLEADR, untested in v0.1.0, turns out not to exist: its VTN has no
webhook sender.

### Added

- **`vtn start --mqtt-client-auth anonymous|token`** (or
  `OPENADRCTL_VTN_MQTT_CLIENT_AUTH`): with `token`, `GET /notifiers` announces
  `OAUTH2_BEARER_TOKEN` with the user name `{clientID}`, and the VTN serves
  **`POST /auth/mqtt`**: a JSON or form login, answered `200
  {"result":"allow"}` for a token the VTN issued to that client ID or for the
  VTN's own publisher (`--mqtt-username`, `OPENADRCTL_VTN_MQTT_PASSWORD`), and
  `403 {"result":"deny"}` otherwise. Each answer is a **`mqtt_login`** record.
  Needs `--mqtt` and a seed with clients (exit 3 otherwise).
- **`scripts/mqtt-token.sh`:** `vtn start` with EMQX 6.3.1 as the broker, its
  HTTP authenticator pointed at `/auth/mqtt`.

### Changed

- **`listen --via mqtt`** reads the authentication method `OAUTH2BEARERTOKEN`,
  as OpenLEADR writes it, as `OAUTH2_BEARER_TOKEN`, and logs in with the
  client's token for it too.

### Verification

- `make check` (coverage 90 %), and the race tests on Linux with Go 1.26.
- A new test runs `vtn start --mqtt-client-auth token` with a broker that asks
  `/auth/mqtt` for every login: Business Logic and a VEN receive
  notifications with their tokens, a password that is not a token exits 4,
  the VTN's publisher logs in as itself, and the endpoint answers JSON, forms,
  another client's token, a wrong method and bad JSON as documented.
- `scripts/mqtt-token.sh` on EMQX 6.3.1: 5 checks passed.
- `scripts/interop.sh` against OpenLEADR (openadr-interop v0.4.0): 25 checks
  passed.
- Webhook delivery from OpenLEADR v0.2.7: a subscription with a callback the
  container reaches is accepted, and nothing is posted to it; its source has
  no webhook sender (its only HTTP client fetches JWKS keys).

### Known limitations

- `/auth/mqtt` checks who logs in, not which topics they subscribe to: keeping
  a VEN to its own topics is for the broker's rules.
- Webhook delivery is tested against openadrctl's own VTN only: no other open
  VTN in openadr-interop sends webhooks.
- Not tested against an OpenADR 3.0.1 VTN. OpenADR 2.0 is not supported.

---

## v0.1.0

**Date:** 2026-10-29  
**Previous release:** none

### Summary

First release. openadrctl is a command-line tool for **OpenADR 3.1.0**, built
on [go-openadr](https://github.com/otfabric/go-openadr) v0.4.0, in every
role: a **VEN** that reads the programs and events meant for it and reports
on them, **Business Logic** that publishes prices and limits and manages
VENs, a **test VTN** served from a seed file, and notifications by webhook,
MQTT and WebSocket. The command line, the JSON output and the exit codes
follow the other otfabric tools (ocppctl, ieee20305ctl, modbusctl), and a
guide shows every scenario with real output, against its own VTN and against
the OpenLEADR VTN of openadr-interop v0.4.0.

### Added

- **`ven` and `bl`:** `list`, `get`, `create`, `update` and `delete` of
  programs, events, reports, VENs, resources, subscriptions and resource
  groups, as far as each role may: objects from flags (names, targets,
  payload descriptors, attributes, intervals from `--type`, `--value`,
  `--start` and `--interval`, or from a CSV file) or from a JSON file
  (`--file`, `-` for stdin). Every object is validated against the schema
  before it is sent; `--dry-run` shows it and sends nothing (a create needs
  no VTN for it). `update` changes only what the flags name. Events need
  `--yes` to be created or changed, every object to be deleted.
- **Searches:** every page by default, one with `--skip` and `--limit`; the
  filters of the API (`--program`, `--event`, `--target`, `--client-name`,
  `--name`, `--ven`, `--active`).
- **`events timeline`** and **`timeline`** (offline): the intervals of an
  event in time, the rows in force at a time (`--at`), sub-intervals,
  CSV that `events create --csv` reads back.
- **`listen --via webhook|mqtt|websocket`:** subscribes, prints one record
  per notification, and deletes its subscription at the end (unless
  `--keep`). The webhook listener serves http or https; MQTT reads the broker
  and the topics of 12 topic sets from the VTN and logs in with the client's
  token when the VTN asks for one.
- **`events watch`:** polls any VTN and prints the events present, created,
  updated and deleted.
- **`notifiers`** and **`topics`:** how the VTN notifies, and its MQTT
  topics.
- **`vtn start`:** the OpenADR 3.1.0 API from a seed file of clients
  (`bl` and `ven`, with the scopes the specification gives them) and objects,
  an OAuth2 token endpoint, webhooks (`--webhooks`, `--insecure-webhooks`),
  MQTT to a broker of your own, WebSockets, resource groups, anonymous
  reads, rate limits, a store kept in a file (with notifications that survive
  a restart), https, DNS-SD advertisement, and one record per request,
  notification and WebSocket. The seed is checked before anything listens,
  and every problem is reported at once. **`vtn generate-config`** writes the
  example seed.
- **`ping`:** connect, TLS, token, API and notifiers, each timed; the exit
  code is that of the step that failed.
- **`token`**, **`discover`** (DNS-SD), **`validate`** (offline, misspelt
  properties included), **`completion`**, **`version`** (with go-openadr's).
- **Connection:** client credentials with token discovery
  (`GET /auth/server`) or a bearer token; secrets only from the environment
  or files; `--ca`, mutual TLS (`--cert`, `--key`), `--insecure`;
  `--timeout`; `--retries` with exponential backoff for what another attempt
  can cure, never resending a create whose outcome is unknown.
- **Output:** `--format text|table|json` on every command with a result,
  JSON Lines for streams, objects as OpenADR 3.1.0 has them
  ([docs/json-output.md](docs/json-output.md)); errors as
  `{"error": {"kind", "code", "message"}, "openadr": {…}}` with the VTN's
  problem object; the exit codes of the other otfabric tools
  ([docs/exitcodes.md](docs/exitcodes.md)).
- **Environment:** every connection flag as `OPENADRCTL_*`; a flag wins; a
  malformed value exits 3.
- **Docs:** README with installation for Linux, macOS and Windows, a guide of
  13 scenarios with real output, exit codes, JSON fields, the VTN and its
  seed file.
- **`scripts/interop.sh`:** openadrctl against the OpenLEADR VTN of
  openadr-interop, in both roles.

### Verification

- `make check`: gofmt, go vet, golangci-lint, `go test -race` and coverage
  (90 %, minimum 85 %), on Linux with Go 1.26.
- The tests run the real command tree against `vtn start` on a free port,
  with an MQTT broker in the process: every noun in both roles, the three
  notification mechanisms, events watch, TLS, the store across a restart,
  timeouts, retries, a token endpoint that misbehaves, and the exit codes 2
  to 6.
- `scripts/interop.sh` against the OpenLEADR VTN of openadr-interop v0.4.0:
  25 checks passed (objects, reports, a VEN's token refused, events watch,
  WebSocket and MQTT notifications).

### Known limitations

- `vtn start` is a test VTN: no administration API, clients only from the
  seed, tokens in memory.
- `vtn start --mqtt` needs a broker of your own.
- Webhook delivery from OpenLEADR is not tested: its VTN does not announce
  webhooks.
- The MQTT login with the client's token (a VTN that announces
  `OAUTH2_BEARER_TOKEN`) is not tested against a broker that checks the
  token: the broker of the OpenLEADR image takes the client secret, given
  with `OPENADRCTL_MQTT_PASSWORD`.
- Not tested against an OpenADR 3.0.1 VTN. OpenADR 2.0 is not supported.
- DNS-SD needs multicast on the local network.

---
