// SPDX-License-Identifier: MIT

package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// A command that changes the VTN and gets an answer that does not show
// whether the VTN carried out its request exits 5 with outcome_unknown: a
// 500, 502 or 504, or a connection lost once the request was sent. A 503
// was not carried out, and a read keeps its code.
func TestOutcomeUnknownByCommand(t *testing.T) {
	const program = `{"id":"p1","createdDateTime":"2030-01-01T00:00:00Z","modificationDateTime":"2030-01-01T00:00:00Z","objectType":"PROGRAM","programName":"p"}`
	// fail answers the requests of method with status, or ends their
	// connection once it has read them (status 0); others get a program.
	fail := func(method string, status int) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			if r.Method == method {
				if status == 0 {
					c, _, err := w.(http.Hijacker).Hijack()
					if err == nil {
						_ = c.Close()
					}
					return
				}
				w.Header().Set("Content-Type", "application/problem+json")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"title":"failed","status":` + strconv.Itoa(status) + `}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/programs" {
				_, _ = w.Write([]byte("[" + program + "]"))
				return
			}
			_, _ = w.Write([]byte(program))
		}))
	}
	type want struct {
		exit int
		code string
	}
	commands := []struct {
		name   string
		method string
		args   []string
		write  bool
	}{
		{"create", http.MethodPost, []string{"programs", "create", "--name", "p"}, true},
		{"update", http.MethodPut, []string{"programs", "update", "p1", "--target", "t"}, true},
		{"delete", http.MethodDelete, []string{"programs", "delete", "p1", "--yes"}, true},
		{"get", http.MethodGet, []string{"programs", "get", "p1"}, false},
		{"list", http.MethodGet, []string{"programs", "list"}, false},
	}
	for _, status := range []int{500, 502, 503, 504, 0} {
		for _, c := range commands {
			var w want
			switch {
			case status == 503:
				w = want{6, "unavailable"}
			case c.write:
				w = want{5, "outcome_unknown"}
			case status == 0:
				w = want{4, "transport_connect_failed"}
			case status == 500:
				w = want{6, "server_error"}
			default:
				w = want{6, "unavailable"}
			}
			srv := fail(c.method, status)
			args := append([]string{"bl"}, c.args...)
			r := run(t, append(args, "--url", srv.URL, "--format", "json")...)
			srv.Close()
			if r.code != w.exit {
				t.Errorf("%s, %d: exit %d, want %d\n%s%s", c.name, status, r.code, w.exit, r.stdout, r.stderr)
				continue
			}
			if e := decode[envelope](t, r); e.Error.Code != w.code {
				t.Errorf("%s, %d: %+v, want %s", c.name, status, e.Error, w.code)
			}
		}
	}
}
