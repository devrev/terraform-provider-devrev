/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

type httpTestTransport func(*http.Request) (*http.Response, error)

func (f httpTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestHTTPClient(t *testing.T) {
	const host = "https://devrev.example"
	const responseState = "result"
	headers := map[string]string{
		"Accept":           "application/json",
		"Authorization":    "test-token",
		"Content-Type":     "application/json",
		"User-Agent":       "terraform-provider-devrev/v1.2.3",
		"X-Devrev-Version": "2024-01-24",
	}

	tests := []struct {
		name          string
		endpoint      string
		payload       string
		status        int
		body          string
		wantState     string
		wantFound     bool
		notFoundError string
		call          func(*testing.T, *HTTPClient, *string) (bool, diag.Diagnostics)
	}{
		{
			name:          "create",
			endpoint:      "iac.create",
			payload:       `{"version":"v1.2.3","object_type":"example","plan":"new state"}`,
			status:        http.StatusCreated,
			body:          `{"state":"result"}`,
			wantState:     responseState,
			notFoundError: "Object Not Found",
			call: func(t *testing.T, c *HTTPClient, state *string) (bool, diag.Diagnostics) {
				return false, c.Create(t.Context(), "example", "new state", state)
			},
		},
		{
			name:      "get",
			endpoint:  "iac.get",
			payload:   `{"version":"v1.2.3","object_type":"example","identity":"test-id"}`,
			status:    http.StatusOK,
			body:      `{"state":"result"}`,
			wantState: responseState,
			wantFound: true,
			call: func(t *testing.T, c *HTTPClient, state *string) (bool, diag.Diagnostics) {
				return c.Get(t.Context(), "example", "test-id", state)
			},
		},
		{
			name:          "update",
			endpoint:      "iac.update",
			payload:       `{"version":"v1.2.3","object_type":"example","state":"old state","plan":"new state"}`,
			status:        http.StatusOK,
			body:          `{"state":"result"}`,
			wantState:     responseState,
			notFoundError: "Object Not Found",
			call: func(t *testing.T, c *HTTPClient, state *string) (bool, diag.Diagnostics) {
				return false, c.Update(t.Context(), "example", "old state", "new state", state)
			},
		},
		{
			name:     "delete",
			endpoint: "iac.delete",
			payload:  `{"version":"v1.2.3","object_type":"example","identity":"test-id"}`,
			status:   http.StatusOK,
			body:     `{}`,
			call: func(t *testing.T, c *HTTPClient, _ *string) (bool, diag.Diagnostics) {
				return false, c.Delete(t.Context(), "example", "test-id")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var wantPayload map[string]string
			if err := json.Unmarshal([]byte(tt.payload), &wantPayload); err != nil {
				t.Fatal(err)
			}
			scenarios := []struct {
				name      string
				status    int
				body      string
				wantState string
				wantFound bool
				wantError string
			}{
				{
					name:      "success",
					status:    tt.status,
					body:      tt.body,
					wantState: tt.wantState,
					wantFound: tt.wantFound,
				},
				{
					name:      "not_found",
					status:    http.StatusNotFound,
					wantError: tt.notFoundError,
				},
				{
					name:      "api_error",
					status:    http.StatusForbidden,
					wantError: "API Request Error",
				},
				{
					name:      "invalid_response",
					status:    tt.status,
					body:      `{`,
					wantError: "Client Response Error",
				},
			}
			for _, scenario := range scenarios {
				t.Run(scenario.name, func(t *testing.T) {
					calls := 0
					client := NewHTTPClient(host, "test-token", "v1.2.3")
					client.httpClient.Transport = httpTestTransport(func(req *http.Request) (*http.Response, error) {
						calls++
						defer req.Body.Close()
						if req.Method != http.MethodPost || req.URL.String() != host+"/internal/"+tt.endpoint {
							t.Errorf("request = %s %s, want POST %s/internal/%s", req.Method, req.URL, host, tt.endpoint)
						}
						for name, want := range headers {
							if got := req.Header.Get(name); got != want {
								t.Errorf("header %s = %q, want %q", name, got, want)
							}
						}
						var payload map[string]string
						if err := json.UnmarshalRead(req.Body, &payload); err != nil {
							t.Errorf("decode request: %v", err)
						} else if !reflect.DeepEqual(payload, wantPayload) {
							t.Errorf("request payload = %v, want %v", payload, wantPayload)
						}
						return &http.Response{
							StatusCode: scenario.status,
							Body:       io.NopCloser(strings.NewReader(scenario.body)),
						}, nil
					})

					var state string
					found, diags := tt.call(t, client, &state)
					if calls != 1 {
						t.Errorf("HTTP requests = %d, want 1", calls)
					}
					if found != scenario.wantFound {
						t.Errorf("found = %t, want %t", found, scenario.wantFound)
					}
					if state != scenario.wantState {
						t.Errorf("state = %q, want %q", state, scenario.wantState)
					}
					if scenario.wantError == "" {
						if len(diags) != 0 {
							t.Errorf("unexpected diagnostics: %v", diags)
						}
					} else if len(diags) != 1 || !diags.HasError() || diags[0].Summary() != scenario.wantError {
						t.Errorf("diagnostics = %v, want one error with summary %q", diags, scenario.wantError)
					}
				})
			}
		})
	}
}

func TestHTTPClientRequestErrors(t *testing.T) {
	tests := []struct {
		name      string
		host      string
		identity  any
		wantCalls int
		wantError string
	}{
		{
			name:      "unsupported_payload",
			host:      "https://devrev.example",
			identity:  make(chan int),
			wantError: "Client Request Error",
		},
		{
			name:      "invalid_host",
			host:      "://invalid-host",
			identity:  "test-id",
			wantError: "Client Request Error",
		},
		{
			name:      "transport_error",
			host:      "https://devrev.example",
			identity:  "test-id",
			wantCalls: 1,
			wantError: "HTTP Client Error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := NewHTTPClient(tt.host, "test-token", "v1.2.3")
			client.httpClient.Transport = httpTestTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				req.Body.Close()
				return nil, errors.New("connection failed")
			})

			var state string
			found, diags := client.Get(t.Context(), "example", tt.identity, &state)
			if found || state != "" {
				t.Errorf("Get returned found = %t and state = %q, want false and empty state", found, state)
			}
			if calls != tt.wantCalls {
				t.Errorf("HTTP requests = %d, want %d", calls, tt.wantCalls)
			}
			if len(diags) != 1 || !diags.HasError() || diags[0].Summary() != tt.wantError {
				t.Errorf("diagnostics = %v, want one error with summary %q", diags, tt.wantError)
			}
		})
	}
}
