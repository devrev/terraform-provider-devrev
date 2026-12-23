/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

type HTTPClient struct {
	// The host to use.
	host string

	// The authorization token to use.
	token string

	// The provider's version.
	version string

	// The HTTP client to use.
	httpClient *http.Client
}

var _ Client = (*HTTPClient)(nil)

func NewHTTPClient(host, token, version string) *HTTPClient {
	return &HTTPClient{
		host:    host,
		token:   token,
		version: version,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type httpClientCreateRequest struct {
	Version    string `json:"version"`
	ObjectType string `json:"object_type"`
	Plan       any    `json:"plan"`
}

type httpClientCreateResponse struct {
	State any `json:"state"`
}

func (c *HTTPClient) Create(ctx context.Context, objectType string, plan, result any) diag.Diagnostics {
	res := httpClientCreateResponse{
		State: result,
	}
	found, diags := c.do(ctx, "iac.create", httpClientCreateRequest{
		Version:    c.version,
		ObjectType: objectType,
		Plan:       plan,
	}, &res)
	if diags.HasError() {
		return diags
	}
	if !found {
		diags.Append(diag.NewErrorDiagnostic("Object Not Found", "The object wasn't found."))
	}
	return diags
}

type httpClientGetRequest struct {
	Version    string `json:"version"`
	ObjectType string `json:"object_type"`
	Identity   any    `json:"identity"`
}

type httpClientGetResponse struct {
	State any `json:"state"`
}

func (c *HTTPClient) Get(ctx context.Context, objectType string, identity, result any) (bool, diag.Diagnostics) {
	res := httpClientGetResponse{
		State: result,
	}
	return c.do(ctx, "iac.get", httpClientGetRequest{
		Version:    c.version,
		ObjectType: objectType,
		Identity:   identity,
	}, &res)
}

type httpClientUpdateRequest struct {
	Version    string `json:"version"`
	ObjectType string `json:"object_type"`
	State      any    `json:"state"`
	Plan       any    `json:"plan"`
}

type httpClientUpdateResponse struct {
	State any `json:"state"`
}

func (c *HTTPClient) Update(ctx context.Context, objectType string, state, plan, result any) diag.Diagnostics {
	res := httpClientUpdateResponse{
		State: result,
	}
	found, diags := c.do(ctx, "iac.update", httpClientUpdateRequest{
		Version:    c.version,
		ObjectType: objectType,
		State:      state,
		Plan:       plan,
	}, &res)
	if diags.HasError() {
		return diags
	}
	if !found {
		diags.Append(diag.NewErrorDiagnostic("Object Not Found", "The object wasn't found."))
	}
	return diags
}

type httpClientDeleteRequest struct {
	Version    string `json:"version"`
	ObjectType string `json:"object_type"`
	Identity   any    `json:"identity"`
}

type httpClientDeleteResponse struct {
	// Empty.
}

func (c *HTTPClient) Delete(ctx context.Context, objectType string, identity any) diag.Diagnostics {
	var res httpClientDeleteResponse
	_, diags := c.do(ctx, "iac.delete", httpClientDeleteRequest{
		Version:    c.version,
		ObjectType: objectType,
		Identity:   identity,
	}, &res)
	return diags
}

func (c *HTTPClient) do(ctx context.Context, endpoint string, payload, result any) (bool, diag.Diagnostics) {
	// Marshal the request payload.
	data, err := json.Marshal(payload)
	if err != nil {
		return false, newErrorDiagnostics(
			"Client Request Error",
			fmt.Sprintf("An error was encountered while marshaling the client request: %v.", err))
	}

	// Prepare the HTTP request.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.host+"/internal/"+endpoint, bytes.NewReader(data))
	if err != nil {
		return false, newErrorDiagnostics(
			"Client Request Error",
			fmt.Sprintf("An error was encountered while preparing the client request: %v.", err))
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "terraform-provider-devrev/"+c.version)
	req.Header.Set("X-Devrev-Version", "2024-01-24")

	// Perform the HTTP request.
	res, err := c.httpClient.Do(req)
	if err != nil {
		return false, newErrorDiagnostics(
			"HTTP Client Error",
			fmt.Sprintf("An error was encountered in the HTTP client: %v.", err))
	}
	defer res.Body.Close()

	// Handle the status code.
	switch res.StatusCode {
	case http.StatusOK, http.StatusCreated:
		// OK, continue.
	case http.StatusNotFound:
		return false, nil
	default:
		return false, newErrorDiagnostics(
			"API Request Error",
			fmt.Sprintf("An error was encountered while calling the DevRev API: %s.",
				http.StatusText(res.StatusCode)))
	}

	// Read the result. Note we may receive more fields than the model
	// understands, in which case we must assume they're computed and drop
	// them from the output state.
	if err := json.UnmarshalRead(res.Body, result); err != nil {
		return false, newErrorDiagnostics(
			"Client Response Error",
			fmt.Sprintf("An error was encountered unmarshaling the client response: %v.", err))
	}
	return true, nil
}
