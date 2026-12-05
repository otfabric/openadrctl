// SPDX-License-Identifier: MIT

package conn

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"

	openadr "github.com/otfabric/go-openadr"

	"github.com/otfabric/openadrctl/internal/errs"
)

// A failure that does not show whether the VTN carried out a request that
// changes state is an unknown outcome, for a command that may change the
// VTN; a read, and a request that was never sent, keep their codes.
func TestClassifyOutcomeByMethod(t *testing.T) {
	type want struct {
		kind errs.Kind
		code string
	}
	unknown := want{errs.KindTimeout, errs.CodeOutcomeUnknown}
	failures := map[string]struct {
		err  func(method string) error
		read want // a read, or a command that changes nothing
	}{
		"500": {func(m string) error { return &openadr.Error{Method: m, Path: "/programs", StatusCode: 500} }, want{errs.KindNegative, errs.CodeServerError}},
		"502": {func(m string) error { return &openadr.Error{Method: m, Path: "/programs", StatusCode: 502} }, want{errs.KindNegative, errs.CodeUnavailable}},
		"504": {func(m string) error { return &openadr.Error{Method: m, Path: "/programs", StatusCode: 504} }, want{errs.KindNegative, errs.CodeUnavailable}},
		"lost": {func(m string) error {
			return &url.Error{Op: opOf(m), URL: "http://vtn/programs", Err: io.EOF}
		}, want{errs.KindTransport, errs.CodeTransportConnectFailed}},
		"reset": {func(m string) error {
			return &url.Error{Op: opOf(m), URL: "http://vtn/programs", Err: &net.OpError{Op: "read", Net: "tcp", Err: errors.New("connection reset by peer")}}
		}, want{errs.KindTransport, errs.CodeTransportConnectFailed}},
		"timeout": {func(m string) error {
			return fmt.Errorf("%w: %w", openadr.ErrTimeout, &url.Error{Op: opOf(m), URL: "http://vtn/programs", Err: timeoutErr{}})
		}, want{errs.KindTimeout, errs.CodeRequestTimeout}},
	}
	// The VTN's answer, or the lack of a connection, says what happened.
	known := map[string]struct {
		err  func(method string) error
		want want
	}{
		"503": {func(m string) error { return &openadr.Error{Method: m, Path: "/programs", StatusCode: 503} }, want{errs.KindNegative, errs.CodeUnavailable}},
		"501": {func(m string) error { return &openadr.Error{Method: m, Path: "/programs", StatusCode: 501} }, want{errs.KindNegative, errs.CodeNotImplemented}},
		"409": {func(m string) error { return &openadr.Error{Method: m, Path: "/programs", StatusCode: 409} }, want{errs.KindNegative, errs.CodeConflict}},
		"429": {func(m string) error { return &openadr.Error{Method: m, Path: "/programs", StatusCode: 429} }, want{errs.KindNegative, errs.CodeTooManyRequests}},
		"refused": {func(m string) error {
			return &url.Error{Op: opOf(m), URL: "http://vtn/programs", Err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}}
		}, want{errs.KindTransport, errs.CodeTransportConnectFailed}},
		"dial timeout": {func(m string) error {
			return fmt.Errorf("%w: %w", openadr.ErrTimeout, &url.Error{Op: opOf(m), URL: "http://vtn/programs", Err: &net.OpError{Op: "dial", Net: "tcp", Err: timeoutErr{}}})
		}, want{errs.KindTimeout, errs.CodeRequestTimeout}},
	}
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		for _, write := range []bool{false, true} {
			changes := write && method != http.MethodGet
			for name, f := range failures {
				w := f.read
				if changes {
					w = unknown
				}
				check(t, fmt.Sprintf("%s %s (write %v)", method, name, write), f.err(method), write, w.kind, w.code)
			}
			for name, f := range known {
				check(t, fmt.Sprintf("%s %s (write %v)", method, name, write), f.err(method), write, f.want.kind, f.want.code)
			}
		}
	}
}

func check(t *testing.T, name string, err error, write bool, kind errs.Kind, code string) {
	t.Helper()
	e, ok := errs.As(Classify(err, write))
	if !ok || e.Kind != kind || e.Code != code {
		t.Errorf("%s: %+v, want %s/%s", name, e, kind, code)
	}
}

// opOf is the Op net/http gives the *url.Error of a request: "Post".
func opOf(method string) string { return method[:1] + strings.ToLower(method[1:]) }

// An answer of the VTN keeps its status and problem in the openadr object
// when its outcome is unknown, and the message says to check.
func TestOutcomeUnknownKeepsTheAnswer(t *testing.T) {
	err := &openadr.Error{Method: http.MethodPost, Path: "/programs", StatusCode: 504, Problem: openadr.Problem{Detail: "the store did not answer in time"}}
	e, ok := errs.As(Classify(err, true))
	if !ok || e.Code != errs.CodeOutcomeUnknown {
		t.Fatalf("%+v", e)
	}
	d, _ := e.Detail.(HTTPDetail)
	if d.Status != 504 || d.Method != http.MethodPost || d.Problem == nil || d.Problem.Detail != "the store did not answer in time" {
		t.Errorf("detail %+v", d)
	}
	if want := "POST /programs: the VTN answered 504 Gateway Timeout: the store did not answer in time (the VTN may have carried out the request: check before you send it again)"; e.Message != want {
		t.Errorf("message %q", e.Message)
	}
}
