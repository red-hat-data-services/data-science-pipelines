// Copyright 2026 The Kubeflow Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"github.com/grpc-ecosystem/grpc-gateway/utilities"
)

// newTestMux registers one handler per method on /apis/v2beta1/pipelines/{id}
// and records which one was invoked. It defaults to GET and DELETE.
func newTestMux(t *testing.T, mux *runtime.ServeMux, methods ...string) *string {
	t.Helper()
	pattern := runtime.MustPattern(runtime.NewPattern(1,
		[]int{
			int(utilities.OpLitPush), 0,
			int(utilities.OpLitPush), 1,
			int(utilities.OpLitPush), 2,
			int(utilities.OpPush), 0,
			int(utilities.OpConcatN), 1,
			int(utilities.OpCapture), 3,
		},
		[]string{"apis", "v2beta1", "pipelines", "id"}, ""))
	if len(methods) == 0 {
		methods = []string{http.MethodGet, http.MethodDelete}
	}
	called := new(string)
	for _, method := range methods {
		m := method
		mux.Handle(m, pattern, func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
			*called = m
			w.WriteHeader(http.StatusOK)
		})
	}
	return called
}

func formPost(override string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/apis/v2beta1/pipelines/abc", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if override != "" {
		req.Header.Set("X-HTTP-Method-Override", override)
	}
	return req
}

// Both CVE-2026-37236 vectors in grpc-gateway v1.16.0. With no override
// header, only a DELETE handler is registered so that the path length
// fallback, which picks a handler by iterating a map, is deterministic.
var methodOverrideVectors = []struct {
	name     string
	override string
	handlers []string
}{
	{name: "override header DELETE", override: http.MethodDelete},
	{name: "override header GET", override: http.MethodGet},
	{name: "no header, fallback to DELETE", handlers: []string{http.MethodDelete}},
}

// TestRuntimeServeMuxRejectsMethodOverride guards against CVE-2026-37236: a
// form-encoded POST must not be dispatched to another method's handler, with
// or without the X-HTTP-Method-Override header.
func TestRuntimeServeMuxRejectsMethodOverride(t *testing.T) {
	for _, tc := range methodOverrideVectors {
		t.Run(tc.name, func(t *testing.T) {
			mux := newRuntimeServeMux()
			called := newTestMux(t, mux, tc.handlers...)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, formPost(tc.override))
			if *called != "" {
				t.Fatalf("form-encoded POST was dispatched to the %s handler", *called)
			}
			if rec.Code == http.StatusOK {
				t.Fatalf("expected the request to be rejected, got %d", rec.Code)
			}
		})
	}
}

// TestDefaultServeMuxIsVulnerable documents both behaviours that
// newRuntimeServeMux turns off, so the regression test above would fail
// without WithDisablePathLengthFallback.
func TestDefaultServeMuxIsVulnerable(t *testing.T) {
	for _, tc := range methodOverrideVectors {
		t.Run(tc.name, func(t *testing.T) {
			mux := runtime.NewServeMux()
			called := newTestMux(t, mux, tc.handlers...)
			mux.ServeHTTP(httptest.NewRecorder(), formPost(tc.override))
			want := tc.override
			if want == "" {
				want = http.MethodDelete
			}
			if *called != want {
				t.Fatalf("expected the default mux to dispatch the form-encoded POST to %s, got handler %q", want, *called)
			}
		})
	}
}

// TestRuntimeServeMuxServesNormalRequests checks the option does not affect
// regular routing.
func TestRuntimeServeMuxServesNormalRequests(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		mux := newRuntimeServeMux()
		called := newTestMux(t, mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, "/apis/v2beta1/pipelines/abc", nil))
		if *called != method || rec.Code != http.StatusOK {
			t.Fatalf("%s: got handler %q, status %d", method, *called, rec.Code)
		}
	}
}
