# Process exit codes

Every command of openadrctl exits with one of these codes. They are a
**stable contract** for scripts: a change is called out in the release notes.
They are the codes of the other otfabric tools (ocppctl, ieee20305ctl,
modbusctl, …).

| Code | Kind (`error.kind`) | Meaning |
|------|---------------------|---------|
| 0 | | Success |
| 2 | `usage` | The command line is wrong: an unknown command or flag, a missing argument, a change that needs `--yes` without it |
| 3 | `invalid_input` | Nothing was sent: a flag, file, certificate, seed or object is invalid; `validate` found an invalid object |
| 4 | `transport` | No conversation with the peer: the connection was refused, the TLS handshake failed, a port could not be opened, a WebSocket or MQTT broker could not be reached |
| 5 | `timeout` | No answer in `--timeout`; or, for a create, update or delete, an answer that does not show whether the VTN carried it out (`outcome_unknown`) |
| 6 | `refused` | The VTN answered with an HTTP error (4xx or 5xx), or its token endpoint refused the client; the `openadr` object has the status and the VTN's problem object |
| 6 | `protocol` | The VTN broke the protocol: an answer that does not decode as OpenADR 3.1.0, a token endpoint that issues no bearer token |
| 7 | | Partial success: some of the work was done. No command of openadrctl returns it today; it keeps this meaning |
| 10 | `output`, `internal` | The result could not be written, or openadrctl failed |
| 130 | `interrupted` | Ctrl-C or SIGTERM before a one-shot command has its result |

`refused` and `protocol` both exit 6: the VTN was reached and talked to, and
the answer is not what the command needed.

## The error object

With `--format json` a failure is one JSON object on stdout, and nothing
else:

```json
{
  "error": {
    "kind": "refused",
    "code": "conflict",
    "message": "DELETE /programs/dynamic-price: the VTN answered 409 Conflict: program dynamic-price still has events"
  },
  "openadr": {
    "method": "DELETE",
    "path": "/programs/dynamic-price",
    "status": 409,
    "problem": {
      "title": "Conflict",
      "status": 409,
      "detail": "program dynamic-price still has events"
    }
  }
}
```

With `--format text` or `table` it is one line on stderr: `error: <message>`.

What a VTN, token endpoint or broker wrote that ends up in `error.message`
(a problem's `detail`, an `error_description`, a broker URL) has its control
characters, bidirectional overrides and bytes that are not UTF-8 written as
Go escapes (`\x1b`, `\n`, `\u202e`), and a message is cut after 1024 bytes
with `...`. The `openadr` object keeps the VTN's text as it was sent. A
password in a URL is shown as `xxxxx`.

A redirect is followed only within the scheme, host and port of the request:
a redirect elsewhere is the answer, so a token endpoint that redirects to
another origin is `token_refused` with its 3xx status, and an API call
`http_error`. Neither the client secret nor the token follows it.
`--debug` adds the causes of the error on stderr, one `cause:` line each,
escaped as the message is and cut after 1024 bytes.

| Field | Meaning |
|-------|---------|
| `error.kind` | One of the kinds above |
| `error.code` | A stable snake_case code; see below |
| `error.message` | For people; it may change between versions |
| `openadr` | Protocol detail, when there is some (omitted otherwise) |
| `openadr.method`, `openadr.path`, `openadr.status` | The request the VTN refused, and its HTTP status |
| `openadr.problem` | The VTN's problem object (RFC 7807): `type`, `title`, `status`, `detail`, `instance`, as far as it gave them |
| `openadr.retry_after` | The wait a 429 or 503 asked for, as a Go duration (`1s`) |
| `openadr.oauth_error` | The OAuth2 error of a refused token request (`invalid_client`, …) |
| `openadr.field` | The property of an invalid object (`programID`, `intervals[0].payloads`) |

## Codes

| Kind | Codes |
|------|-------|
| `usage` | `invalid_input` (what the command-line parser rejects), `confirmation_required` (`events create`, `events update` and every `delete` without `--yes`) |
| `invalid_input` | `invalid_input` (also a file or stdin of more than 16 MiB: an object, a `--csv`; a `--value` or `--attribute` value written as a decimal too large for a number, such as `1e400`), `invalid_format` (`--format`), `invalid_url` (`--url`, `--token-url` that is not an http or https URL, `--public-url`, `--callback-url`, `--broker`, `--mqtt`), `invalid_flag_combination` (`--value` and `--csv`, `--tls-cert` without `--tls-key`, `--callback-url` and `--websocket`, …), `invalid_config` (a seed that does not load or validate, or is larger than 16 MiB, a seed without clients and without `--anonymous`, a `--store` that does not open), `invalid_object` (an object that breaks the OpenADR schema: `validate`, and every create and update before it sends), `not_in_revision` (an operation the revision of `--spec` does not have: notifiers, MQTT topics and resource groups with `--spec 3.0.1`; nothing is sent), `invalid_certificate` (a certificate, key or CA file that does not load; `vtn start` also refuses a `--tls-cert` or `--tls-key` larger than 16 MiB), `input_file_open_failed`, `input_decode_failed` (a file that is not JSON, a property OpenADR 3.1.0 does not have, a CSV that does not parse), `output_file_create_failed` (`vtn generate-config --output` of a file that exists, without `--force`) |
| `transport` | `transport_connect_failed` (no TCP connection, a broker that never accepted the subscription, a broker that refused the login of `listen --via mqtt`, also after a reconnect), `transport_tls_failed` (a certificate either end refused), `connection_lost` (a WebSocket that did not open), `listen_failed` (`vtn start --listen`, `listen --listen`) |
| `timeout` | `request_timeout` (no answer to a request that changes nothing, or one that was never sent: no token could be had, or no connection was made in time), `outcome_unknown` (a create, update or delete whose outcome is not known: no answer in time, a connection lost once the request was sent, or a 500, 502, 504 or other 5xx but 501 and 503; the VTN may have carried it out, so check before you resend; `openadr` has the status and problem of an answer) |
| `refused` | `bad_request` (400), `unauthorized` (401), `forbidden` (403), `not_found` (404), `conflict` (409), `too_many_requests` (429), `not_implemented` (501, or no MQTT broker announced), `unavailable` (502, 503, 504; for a create, update or delete only 503: see `outcome_unknown`), `server_error` (other 5xx; for a create, update or delete: `outcome_unknown`), `http_error` (any other status), `token_refused` (the token endpoint refused the credentials) |
| `protocol` | `invalid_response` (an answer that does not decode; a token endpoint that issues no bearer token, or one with characters a bearer token does not have; a token endpoint `GET /auth/server` names that is not an http or https URL, or not https for a VTN reached over https; more than 10 redirects; a search that returns more than `--max-objects` objects, or more than the 1000000 objects or 1 GiB of them as JSON that a search keeps; for `listen`, a subscription created without a valid ID, a broker announced in `GET /notifiers` that is not an `mqtt://` or `mqtts://` URL, a set of topics the VTN names no topic for, and a broker without TLS announced for a login with the client's token by a VTN reached over https) |
| `output` | `json_encode_failed`, `table_render_failed`, `output_write_failed`, `output_file_write_failed` |
| `internal` | `internal_unexpected` |
| `interrupted` | `context_canceled` (interrupted before a result) |

## Streaming commands

`listen`, `events watch` and `vtn start` write one record per event.
Interrupting them (Ctrl-C, SIGTERM), `--count` or the end of `--duration`
ends the stream normally: exit 0. `discover` writes one result, at its end.

- `listen` exits with the error's code when it cannot start: the
  subscription is refused (6), the WebSocket or the broker cannot be reached
  (4), what the VTN announced cannot be used (6, `invalid_response`: see
  `protocol` above). With `--via mqtt`, a VTN reached over https that
  announces a broker without TLS for a login with the client's token is not
  sent the token in the clear: give `--broker` to choose that broker
  anyway. With `--via webhook`, a request that does not arrive whole within
  `--timeout` is cut off. A `--duration` that ends before the WebSocket or the broker is ready
  is a failure (4), not an end. A connection that is lost later is made
  again, with `warning:` and `listening: … again` lines on stderr; with
  `--via mqtt`, a login the broker refuses then ends the command with 4
  (with the client's token as the password: after one more login with a new
  token).
- `events watch` exits with the error's code when a search fails, 6 for a
  search past `--max-objects` or past what a search keeps.
- `vtn start` exits 3 when its seed, certificates or flags are invalid
  (every problem of a seed is reported at once), and 4 when it cannot listen.
- `discover` exits 4 when it cannot use multicast; finding no VTN is a
  result (`no VTN answered`), exit 0.

## `ping`

`ping` writes its result, every step with its status, also when a step
fails, and exits with the code of the failure: 4 when the VTN cannot be
reached or the TLS handshake fails, 6 when the token endpoint or the API
refuses, 5 when a step times out. A VTN that answers `GET /notifiers` with
501 has no notifiers; that is not a failure.

## `validate`

A valid object exits 0. An invalid one exits 3 with `invalid_object` and the
property in `openadr.field`; a file that is not JSON, or has a property
OpenADR 3.1.0 does not have, exits 3 with `input_decode_failed`.

## Commands that change the VTN

Creates, updates and deletes send their request once, unless `--retries`
allows another attempt for what one can cure (no answer, 429,
502–504). A create (POST) that got no answer, or a 502 or 504, is never sent
again; an update or delete is the same each time, and is retried.

When the last attempt leaves open whether the VTN carried out the request,
the command exits 5 with `outcome_unknown`: no answer in time, a connection
lost once the request was sent, or a 500, 502, 504 or other 5xx but 501 and
503. The VTN may have created, changed or deleted the object: get or list it
before you send the request again. A 503 was not carried out (`unavailable`,
exit 6), and a connection that was never made sent nothing (exit 4). A read
keeps `unavailable` and `server_error` (exit 6), including the read an update
makes first.

Events need `--yes` to be created or changed, and every object needs it to
be deleted: exit 2 with `confirmation_required` otherwise. `--dry-run` shows
the object a create or update would send, and sends nothing.

**Organisation table:** these codes follow the OT Fabric CLI exit-code table. openadrctl does not use `1`, `8` and `9`, and no command returns `7` today: they keep their organisation meaning and are not reused for anything else.

**Format variable:** `OPENADRCTL_FORMAT` is the name to use; `OPENADRCTL_OUTPUT_FORMAT` stays accepted. When both are set, `OPENADRCTL_FORMAT` wins.
