// Copyright (C) 2025 - 2026 ANSYS, Inc. and/or its affiliates.
// SPDX-License-Identifier: MIT
//
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package apierror

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ansys/snps-ai-sharedtypes/pkg/sharedtypes"
)

// Reserved ErrorInfo metadata keys that carry the non-metadata fields of an error over gRPC.
const (
	grpcKeyHint          = "hint"
	grpcKeyRetryable     = "retryable"
	grpcKeyRunTerminated = "run_terminated"
	grpcKeyErrorId       = "error_id"
	grpcKeyDebug         = "debug"
)

var reservedGrpcKeys = map[string]bool{
	grpcKeyHint: true, grpcKeyRetryable: true, grpcKeyRunTerminated: true, grpcKeyErrorId: true, grpcKeyDebug: true,
}

///////////////////////////////////
// gRPC
///////////////////////////////////

// GRPCStatus implements the interface used by grpc-go to convert returned errors
// into a status. The status carries an ErrorInfo detail with the reason and metadata.
// The debug text is included unless production mode is on.
func (e *Error) GRPCStatus() *status.Status {
	return StatusFromResponse(e.Response(!productionMode()))
}

// StatusFromResponse builds a gRPC status from a (possibly sanitized) error response.
func StatusFromResponse(resp *sharedtypes.ErrorResponse) *status.Status {
	if resp == nil {
		return status.New(codes.OK, "")
	}
	code := StatusFromName(resp.Status)
	st := status.New(code, resp.Message)

	metadata := make(map[string]string, len(resp.Metadata)+5)
	for k, v := range resp.Metadata {
		if !reservedGrpcKeys[k] {
			metadata[k] = v
		}
	}
	if resp.Hint != "" {
		metadata[grpcKeyHint] = resp.Hint
	}
	if resp.ErrorId != "" {
		metadata[grpcKeyErrorId] = resp.ErrorId
	}
	if resp.Debug != "" {
		metadata[grpcKeyDebug] = resp.Debug
	}
	metadata[grpcKeyRetryable] = strconv.FormatBool(resp.Retryable)
	metadata[grpcKeyRunTerminated] = strconv.FormatBool(resp.RunTerminated)

	withDetails, err := st.WithDetails(&errdetails.ErrorInfo{
		Reason:   resp.Reason,
		Domain:   Domain,
		Metadata: metadata,
	})
	if err != nil {
		return st
	}
	return withDetails
}

// responseFromStatus restores an error response from a gRPC status that carries an ErrorInfo of this Domain.
func responseFromStatus(st *status.Status) (*sharedtypes.ErrorResponse, bool) {
	for _, detail := range st.Details() {
		info, ok := detail.(*errdetails.ErrorInfo)
		if !ok || info.GetDomain() != Domain {
			continue
		}
		resp := &sharedtypes.ErrorResponse{
			Code:    HTTPStatusFromCode(st.Code()),
			Status:  StatusName(st.Code()),
			Reason:  info.GetReason(),
			Message: st.Message(),
		}
		for k, v := range info.GetMetadata() {
			switch k {
			case grpcKeyHint:
				resp.Hint = v
			case grpcKeyErrorId:
				resp.ErrorId = v
			case grpcKeyDebug:
				resp.Debug = v
			case grpcKeyRetryable:
				resp.Retryable = v == "true"
			case grpcKeyRunTerminated:
				resp.RunTerminated = v == "true"
			default:
				if resp.Metadata == nil {
					resp.Metadata = map[string]string{}
				}
				resp.Metadata[k] = v
			}
		}
		return resp, true
	}
	return nil, false
}

// FromGRPC classifies an error returned by a gRPC call to an internal service.
//
// Classified errors (in-process *Error, or a status with an ErrorInfo of this
// Domain) are restored as they are. Otherwise transport-level codes are mapped to
// dependency errors, and any other code is classified with the fallback reason.
// The dependency is recorded in metadata.dependency for transport-level errors.
func FromGRPC(err error, dependency string, fallback Reason) *Error {
	if err == nil {
		return nil
	}
	if e, ok := As(err); ok {
		return e
	}
	st, ok := status.FromError(err)
	if !ok {
		return FromTransport(err, dependency, fallback)
	}
	if resp, ok := responseFromStatus(st); ok {
		return FromResponse(resp)
	}
	switch st.Code() {
	case codes.Unavailable:
		return New(DependencyUnavailable).WithDependency(dependency).Wrap(err)
	case codes.DeadlineExceeded:
		return New(DependencyTimeout).WithDependency(dependency).Wrap(err)
	case codes.Canceled:
		return New(Cancelled).Wrap(err)
	case codes.Unauthenticated, codes.PermissionDenied:
		// The server's own credentials for the internal service are wrong.
		return New(ServerMisconfigured).WithDependency(dependency).Wrap(err)
	default:
		return New(fallback).WithDependency(dependency).Wrap(err)
	}
}

///////////////////////////////////
// HTTP and transport
///////////////////////////////////

// FromHTTP classifies a non-success HTTP response from an internal service.
//
// If the body contains a structured error response (either the response itself
// or wrapped as {"error": {...}}) it is restored. Otherwise the status code is
// mapped: 401/403 → SERVER_MISCONFIGURED, 408/504 → DEPENDENCY_TIMEOUT,
// 429/502/503 → DEPENDENCY_UNAVAILABLE, anything else → fallback.
func FromHTTP(statusCode int, body []byte, dependency string, fallback Reason) *Error {
	if resp, ok := parseErrorBody(body); ok {
		return FromResponse(resp)
	}
	cause := fmt.Errorf("HTTP %d: %s", statusCode, truncate(string(body), 1024))
	var e *Error
	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		e = New(ServerMisconfigured)
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		e = New(DependencyTimeout)
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable:
		e = New(DependencyUnavailable)
	default:
		e = New(fallback)
	}
	return e.WithDependency(dependency).Wrap(cause)
}

// FromTransport classifies an error that occurred while calling an internal service
// (connection refused, DNS failure, timeout). Classified errors are returned as they are.
func FromTransport(err error, dependency string, fallback Reason) *Error {
	if err == nil {
		return nil
	}
	if e, ok := As(err); ok {
		return e
	}
	if errors.Is(err, context.Canceled) {
		return New(Cancelled).Wrap(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return New(DependencyTimeout).WithDependency(dependency).Wrap(err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return New(DependencyTimeout).WithDependency(dependency).Wrap(err)
		}
		return New(DependencyUnavailable).WithDependency(dependency).Wrap(err)
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return New(DependencyUnavailable).WithDependency(dependency).Wrap(err)
	}
	return New(fallback).WithDependency(dependency).Wrap(err)
}

// HTTPBody is the JSON body of an HTTP error response.
type HTTPBody struct {
	Error *sharedtypes.ErrorResponse `json:"error"`
}

func parseErrorBody(body []byte) (*sharedtypes.ErrorResponse, bool) {
	if len(body) == 0 {
		return nil, false
	}
	var wrapped HTTPBody
	if err := json.Unmarshal(body, &wrapped); err == nil && wrapped.Error != nil && wrapped.Error.Reason != "" {
		return wrapped.Error, true
	}
	var direct sharedtypes.ErrorResponse
	if err := json.Unmarshal(body, &direct); err == nil && direct.Reason != "" {
		return &direct, true
	}
	// FastAPI: {"detail": {...}}
	var fastapi struct {
		Detail *sharedtypes.ErrorResponse `json:"detail"`
	}
	if err := json.Unmarshal(body, &fastapi); err == nil && fastapi.Detail != nil && fastapi.Detail.Reason != "" {
		return fastapi.Detail, true
	}
	return nil, false
}
