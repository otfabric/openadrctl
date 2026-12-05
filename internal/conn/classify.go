// SPDX-License-Identifier: MIT

package conn

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	openadr "github.com/otfabric/go-openadr"
	"github.com/otfabric/go-openadr/client"

	"github.com/otfabric/openadrctl/internal/errs"
)

// HTTPDetail is the openadr object of a JSON error for an answer of a VTN:
// see docs/json-output.md.
type HTTPDetail struct {
	Method     string   `json:"method,omitempty"`
	Path       string   `json:"path,omitempty"`
	Status     int      `json:"status,omitempty"`
	Problem    *Problem `json:"problem,omitempty"`
	RetryAfter string   `json:"retry_after,omitempty"`
	// OAuthError is the RFC 6749 error code of a token endpoint.
	OAuthError string `json:"oauth_error,omitempty"`
	// Field is the property a validation failed on.
	Field string `json:"field,omitempty"`
}

// Problem is the problem object (RFC 9457) a VTN answered with.
type Problem struct {
	Type     string `json:"type,omitempty"`
	Title    string `json:"title,omitempty"`
	Status   int    `json:"status,omitempty"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

// Classify maps what a call to a VTN returned to a typed error of the tool.
// write says whether the call may have changed the VTN. Then a failure that
// does not show whether the VTN carried out a request that changes state
// (POST, PUT, DELETE) is an unknown outcome (CodeOutcomeUnknown): no answer
// in time, a connection lost once the request was sent, and a 5xx other
// than 501 and 503. A request that reads keeps its code.
//
// The message of the error it makes is safe to print: what a VTN, a token
// endpoint or a peer put in it (a problem's detail, an error_description)
// has its control characters escaped (Clean), and it is cut at
// maxMessage bytes. The openadr detail keeps what the VTN sent: JSON escapes
// it.
func Classify(err error, write bool) error {
	if err == nil {
		return nil
	}
	if _, ok := errs.As(err); ok {
		return err
	}
	out := classify(err, write)
	if e, ok := errs.As(out); ok {
		e.Message = Clean(e.Message)
	}
	return out
}

// maxMessage is the longest message Classify makes, in bytes.
const maxMessage = 1024

// Clean makes text that came from the network safe to print on one line:
// control characters (newline and tab included), DEL, C1 controls, the
// bidirectional overrides and line separators of Unicode, and bytes that are
// not UTF-8 written as Go escapes, as the output of the tool writes them;
// and cut after maxMessage bytes with "...".
func Clean(s string) string {
	s = escape(s)
	if len(s) <= maxMessage {
		return s
	}
	cut := maxMessage
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "..."
}

func escape(s string) string {
	safe := true
	for _, r := range s {
		if unsafeRune(r) {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size <= 1:
			_, _ = fmt.Fprintf(&b, `\x%02x`, s[i])
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case unsafeRune(r) && r < 0x100:
			_, _ = fmt.Fprintf(&b, `\x%02x`, r)
		case unsafeRune(r):
			_, _ = fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
		i += size
	}
	return b.String()
}

// unsafeRune reports a rune a terminal may act on rather than show; an
// invalid byte decodes as utf8.RuneError.
func unsafeRune(r rune) bool {
	switch {
	case r == utf8.RuneError, unicode.Is(unicode.Cc, r):
		return true
	case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069, r == 0x2028, r == 0x2029:
		return true
	}
	return false
}

func classify(err error, write bool) error {
	if errors.Is(err, ErrNoToken) {
		// The request was not sent: a timeout leaves nothing unknown.
		write = false
	}
	var apiErr *openadr.Error
	var tokErr *client.TokenError
	var valErr *openadr.ValidationError
	switch {
	case errors.Is(err, context.Canceled):
		return errs.New(errs.KindInterrupted, errs.CodeContextCanceled, "interrupted", err)
	case errors.As(err, &tokErr):
		d := HTTPDetail{Status: tokErr.StatusCode, OAuthError: tokErr.Code}
		code := errs.CodeTokenRefused
		switch {
		case errors.Is(err, openadr.ErrTooManyRequests):
			code = errs.CodeTooManyRequests
		case errors.Is(err, openadr.ErrServer):
			code = errs.CodeServerError
		}
		return errs.New(errs.KindNegative, code, "the token endpoint refused the client: "+strings.TrimPrefix(tokErr.Error(), "openadr: "), err).WithDetail(d)
	case errors.As(err, &apiErr):
		return apiError(err, apiErr, write && mayHaveActed(err) && uncertain(apiErr))
	case errors.Is(err, openadr.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		if write && mayHaveActed(err) {
			return errs.New(errs.KindTimeout, errs.CodeOutcomeUnknown, "no answer in time; the VTN may have carried out the request, which is not sent again: "+short(err), err)
		}
		return errs.New(errs.KindTimeout, errs.CodeRequestTimeout, "no answer in time: "+short(err), err)
	case errors.Is(err, openadr.ErrProtocol):
		return errs.New(errs.KindProtocol, errs.CodeInvalidResponse, short(err), err)
	case errors.As(err, &valErr):
		return errs.InvalidInput(errs.CodeInvalidObject, short(err)+" (nothing was sent)", err).WithDetail(HTTPDetail{Field: valErr.Field})
	case errors.Is(err, openadr.ErrConfiguration):
		return errs.InvalidInput(errs.CodeInvalidConfig, short(err), err)
	case errors.Is(err, errors.ErrUnsupported):
		return errs.InvalidInput(errs.CodeNotInRevision, short(err)+" (nothing was sent)", err)
	}
	var certErr *tls.CertificateVerificationError
	var unknownAuth x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	if errors.As(err, &certErr) || errors.As(err, &unknownAuth) || errors.As(err, &hostErr) ||
		strings.Contains(err.Error(), "tls: ") || strings.Contains(err.Error(), "x509: ") {
		return errs.New(errs.KindTransport, errs.CodeTransportTLSFailed, "the TLS handshake failed: "+short(err)+" (--ca names the CA of the VTN)", err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return classify(fmt.Errorf("%w: %w", openadr.ErrTimeout, err), write)
	}
	if write && mayHaveActed(err) {
		return errs.New(errs.KindTimeout, errs.CodeOutcomeUnknown, "the connection was lost after the request was sent; the VTN may have carried it out: check before you send it again: "+short(err), err)
	}
	return errs.New(errs.KindTransport, errs.CodeTransportConnectFailed, short(err), err)
}

// mayHaveActed reports whether a request that failed with err may have
// reached the VTN and changed it, as go-openadr's client decides which
// requests it may send again (client.RetryPolicy): one that changes state
// (not GET or HEAD), unless the connection to the VTN was never made. A
// failure that does not say which request it was is taken to be of the
// request that changes state.
func mayHaveActed(err error) bool {
	method := ""
	if e, ok := errors.AsType[*openadr.Error](err); ok {
		method = e.Method
	} else if e, ok := errors.AsType[*url.Error](err); ok {
		method = strings.ToUpper(e.Op)
	}
	if method == http.MethodGet || method == http.MethodHead {
		return false
	}
	op, ok := errors.AsType[*net.OpError](err)
	return !ok || op.Op != "dial"
}

// uncertain reports whether an answer leaves open whether the VTN carried
// out the request: a 5xx (openadr.ErrServer: "the request may or may not
// have been carried out"), but not a 501, an operation the VTN does not
// have, nor a 503, which go-openadr documents as a request not carried out.
func uncertain(e *openadr.Error) bool {
	return errors.Is(e, openadr.ErrServer) && !errors.Is(e, openadr.ErrNotImplemented) && e.StatusCode != http.StatusServiceUnavailable
}

func apiError(err error, e *openadr.Error, unknown bool) error {
	d := HTTPDetail{Method: e.Method, Path: e.Path, Status: e.StatusCode}
	if e.Problem != (openadr.Problem{}) {
		p := Problem(e.Problem)
		d.Problem = &p
	}
	if e.RetryAfter > 0 {
		d.RetryAfter = e.RetryAfter.String()
	}
	code := errs.CodeHTTPError
	switch {
	case errors.Is(err, openadr.ErrBadRequest):
		code = errs.CodeBadRequest
	case errors.Is(err, openadr.ErrUnauthorized):
		code = errs.CodeUnauthorized
	case errors.Is(err, openadr.ErrForbidden):
		code = errs.CodeForbidden
	case errors.Is(err, openadr.ErrNotFound):
		code = errs.CodeNotFound
	case errors.Is(err, openadr.ErrConflict):
		code = errs.CodeConflict
	case errors.Is(err, openadr.ErrTooManyRequests):
		code = errs.CodeTooManyRequests
	case errors.Is(err, openadr.ErrNotImplemented):
		code = errs.CodeNotImplemented
	case errors.Is(err, openadr.ErrUnavailable):
		code = errs.CodeUnavailable
	case errors.Is(err, openadr.ErrServer):
		code = errs.CodeServerError
	}
	msg := fmt.Sprintf("%s %s: the VTN answered %d %s", e.Method, e.Path, e.StatusCode, http.StatusText(e.StatusCode))
	if e.Problem.Detail != "" {
		msg += ": " + e.Problem.Detail
	} else if e.Problem.Title != "" && e.Problem.Title != http.StatusText(e.StatusCode) {
		msg += ": " + e.Problem.Title
	}
	if unknown {
		msg += " (the VTN may have carried out the request: check before you send it again)"
		return errs.New(errs.KindTimeout, errs.CodeOutcomeUnknown, msg, err).WithDetail(d)
	}
	switch code {
	case errs.CodeUnauthorized:
		msg += " (give --client-id and a secret, or a token)"
	case errs.CodeNotImplemented:
		msg += " (the VTN does not offer this)"
	}
	return errs.New(errs.KindNegative, code, msg, err).WithDetail(d)
}

// short is the text of err without the package prefix.
func short(err error) string { return strings.TrimPrefix(err.Error(), "openadr: ") }
