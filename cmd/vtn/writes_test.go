// SPDX-License-Identifier: MIT

package vtn

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	openadr "github.com/otfabric/go-openadr"
	"github.com/otfabric/go-openadr/auth"
	"github.com/otfabric/go-openadr/server"
	"github.com/otfabric/go-openadr/server/storage"
)

// heldStore is a memory store whose first update of a program, once
// armed, waits in the store until released.
type heldStore struct {
	storage.Store
	programs *heldPrograms
}

func (s heldStore) Programs() storage.Collection[openadr.Program, storage.ProgramFilter] {
	return s.programs
}

type heldPrograms struct {
	storage.Collection[openadr.Program, storage.ProgramFilter]
	armed   chan struct{}
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (p *heldPrograms) Update(ctx context.Context, v openadr.Program) error {
	select {
	case <-p.armed:
		held := false
		p.once.Do(func() { held = true })
		if held {
			close(p.entered)
			<-p.release
		}
	default:
	}
	return p.Collection.Update(ctx, v)
}

// serveWithDeadlines serves h as vtn start does, with limit, and returns
// its base URL.
func serveWithDeadlines(t *testing.T, h http.Handler, limit time.Duration) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	hs := &http.Server{Handler: withDeadlines(h, limit), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = hs.Serve(l) }()
	t.Cleanup(func() { _ = hs.Close() })
	return "http://" + l.Addr().String()
}

func put(ctx context.Context, url, body string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer bl")
	req.Header.Set("Content-Type", "application/json")
	return http.DefaultClient.Do(req)
}

// A write that waits for another write of the same object is given up by
// go-openadr when its request's context ends (v0.11.0). vtn start ends
// that context before the request's limit, so that the client gets the
// 503 rather than a connection closed without an answer.
func TestWriteThatWaitsIsAnsweredWithinItsLimit(t *testing.T) {
	mem := storage.NewMemory()
	programs := &heldPrograms{Collection: mem.Programs(),
		armed: make(chan struct{}), entered: make(chan struct{}), release: make(chan struct{})}
	vtn, err := server.New(server.Config{
		Store: heldStore{Store: mem, programs: programs},
		Validator: auth.ValidatorFunc(func(context.Context, string) (auth.Identity, error) {
			return auth.Identity{ClientID: "bl", Scopes: auth.BusinessLogicScopes()}, nil
		}),
		TokenURL: "http://127.0.0.1/auth/token",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = vtn.Close() }()
	const limit = 600 * time.Millisecond
	base := serveWithDeadlines(t, vtn, limit)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/programs", strings.NewReader(`{"programName":"p"}`))
	req.Header.Set("Authorization", "Bearer bl")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	created, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create = %d %s", resp.StatusCode, created)
	}
	id := between(string(created), `"id":"`, `"`)
	if id == "" {
		t.Fatalf("no id in %s", created)
	}

	// The first update holds the program while the store stores it.
	close(programs.armed)
	held := make(chan struct{})
	go func() {
		defer close(held)
		if resp, err := put(ctx, base+"/programs/"+id, `{"programName":"p1"}`); err == nil {
			_ = resp.Body.Close()
		}
	}()
	select {
	case <-programs.entered:
	case <-ctx.Done():
		t.Fatal("the first update did not reach the store")
	}

	started := time.Now()
	resp, err = put(ctx, base+"/programs/"+id, `{"programName":"p2"}`)
	if err != nil {
		t.Fatalf("the update that waits got no answer: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("the update that waits = %d %s, want 503", resp.StatusCode, body)
	}
	if took := time.Since(started); took > limit {
		t.Errorf("the update that waits was answered after %s, beyond its limit %s", took, limit)
	}
	close(programs.release)
	<-held
}

// between returns what s has between the first before and the next after.
func between(s, before, after string) string {
	_, rest, ok := strings.Cut(s, before)
	if !ok {
		return ""
	}
	v, _, _ := strings.Cut(rest, after)
	return v
}

func TestRequestContextEndsBeforeItsLimit(t *testing.T) {
	for _, limit := range []time.Duration{200 * time.Millisecond, time.Minute} {
		var left time.Duration
		h := withDeadlines(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			if end, ok := r.Context().Deadline(); ok {
				left = time.Until(end)
			}
		}), limit)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/programs", nil))
		if want := limit - answerTime(limit); left <= 0 || left > want {
			t.Errorf("limit %s: the request's context ends in %s, want at most %s", limit, left, want)
		}
	}
	if got := answerTime(time.Minute); got != time.Second {
		t.Errorf("answerTime(1m) = %s, want 1s", got)
	}
	if got := answerTime(200 * time.Millisecond); got != 20*time.Millisecond {
		t.Errorf("answerTime(200ms) = %s, want 20ms", got)
	}
}
