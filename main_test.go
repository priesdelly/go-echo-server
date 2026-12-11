package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListenAddr(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{"default when unset", "", ":8080"},
		{"from ECHO_PORT", "9191", ":9191"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ECHO_PORT", tt.env)
			if got := listenAddr(); got != tt.want {
				t.Errorf("listenAddr() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRootRouteHandlerEchoesRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/abc?x=1", strings.NewReader("hello"))
	req.Header.Set("X-Test", "1")
	rec := httptest.NewRecorder()

	rootRouteHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got HTTPRequestDetails
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodPost || got.Path != "/abc?x=1" || got.Body != "hello" {
		t.Errorf("got %+v", got)
	}
	if v := http.Header(got.Header).Get("X-Test"); v != "1" {
		t.Errorf("header X-Test = %q, want 1", v)
	}
}

func TestRootRouteHandlerStatusCodes(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		wantCode int
	}{
		{"sleep zero", "/?sleep=0", http.StatusOK},
		{"sleep not a number", "/?sleep=abc", http.StatusBadRequest},
		{"status 202", "/?status=202", http.StatusAccepted},
		{"status not a number", "/?status=abc", http.StatusBadRequest},
		{"status below range", "/?status=99", http.StatusBadRequest},
		{"status above range", "/?status=600", http.StatusBadRequest},
		{"status 599 is upper bound", "/?status=599", 599},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			rec := httptest.NewRecorder()

			rootRouteHandler(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
		})
	}
}
