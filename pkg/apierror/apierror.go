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

// Package apierror defines the structured error model shared by all services.
//
// Every error that can reach a client is an *Error with a canonical status
// (gRPC code, mapped to HTTP), a stable UPPER_SNAKE reason, a client-safe
// message, an optional hint and metadata that locates the failure. The
// internal cause chain is kept for the logs and is never sent to clients in
// production mode.
//
// The error survives service hops: over gRPC as a status with an ErrorInfo
// detail (GRPCStatus / FromGRPC), over WebSocket and HTTP as a
// sharedtypes.ErrorResponse (Response / FromResponse).
package apierror

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"

	"github.com/ansys/snps-ai-sharedtypes/pkg/config"
	"github.com/ansys/snps-ai-sharedtypes/pkg/logging"
	"github.com/ansys/snps-ai-sharedtypes/pkg/sharedtypes"
)

// Domain is the ErrorInfo domain used for all errors of the system.
const Domain = "synopsys-ai-tools"

// maxDebugLength caps the length of the debug text sent to clients in development mode.
const maxDebugLength = 4096

// Standard metadata keys. Metadata is client-visible: only put client-safe values in it.
const (
	MetaWorkflowId        = "workflow_id"
	MetaWorkflowRunId     = "workflow_run_id"
	MetaNodeId            = "node_id"
	MetaNodeName          = "node_name"
	MetaFunction          = "function"
	MetaBinary            = "binary"
	MetaTool              = "tool"
	MetaField             = "field"
	MetaResource          = "resource"
	MetaFeature           = "feature"
	MetaConfigKey         = "config_key"
	MetaDependency        = "dependency"
	MetaProvider          = "provider"
	MetaModel             = "model"
	MetaHttpStatus        = "http_status"
	MetaRetryAfterSeconds = "retry_after_seconds"
	// MetaDetail holds the specific message of a product fault, for support; clients
	// show the generic message of the reason instead.
	MetaDetail = "detail"
)

// Dependency names used in metadata.dependency. They describe the function of a
// backend service, never the name of an internal module.
const (
	DepLlm                 = "llm"
	DepFunctionRuntime     = "function_runtime"
	DepCodeExecution       = "code_execution"
	DepConversationStorage = "conversation_storage"
	DepGraphDatabase       = "graph_database"
	DepVectorDatabase      = "vector_database"
	DepDocumentDatabase    = "document_database"
	DepKnowledgeWiki       = "knowledge_wiki"
	DepEmbedding           = "embedding"
	DepIdentityProvider    = "identity_provider"
)

// Error is the structured error type. Create it with New or Newf.
type Error struct {
	Status        codes.Code
	Reason        Reason
	Message       string
	Hint          string
	Metadata      map[string]string
	Retryable     bool
	RunTerminated bool
	ErrorId       string

	cause    error  // internal cause chain (logs only)
	upstream string // debug text received from an upstream service (logs only)
	reported bool   // whether the error was already logged by Report
}

// New creates an error with the default message, hint and status of the reason.
func New(reason Reason) *Error {
	info, _ := Info(reason)
	return &Error{
		Status:    info.Status,
		Reason:    reason,
		Message:   info.Message,
		Hint:      info.Hint,
		Retryable: info.Retryable,
	}
}

// Newf creates an error with a custom client-facing message.
// The message must be client-safe: no internal module names, secrets or stack traces.
// For product faults (see ReasonInfo.ProductFault) the message is sent as metadata.detail
// and clients get the generic message of the reason.
func Newf(reason Reason, format string, args ...interface{}) *Error {
	e := New(reason)
	e.Message = fmt.Sprintf(format, args...)
	return e
}

// Error implements the error interface. The text contains the internal cause and is meant for logs.
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(string(e.Reason))
	b.WriteString(": ")
	b.WriteString(e.Message)
	if debug := e.Debug(); debug != "" {
		b.WriteString(": ")
		b.WriteString(debug)
	}
	return b.String()
}

// Unwrap returns the internal cause.
func (e *Error) Unwrap() error {
	return e.cause
}

// Debug returns the internal details: the cause chain and any upstream debug text.
func (e *Error) Debug() string {
	parts := make([]string, 0, 2)
	if e.cause != nil {
		parts = append(parts, e.cause.Error())
	}
	if e.upstream != "" {
		parts = append(parts, e.upstream)
	}
	return strings.Join(parts, "; ")
}

// Wrap attaches an internal cause. The cause is logged but never shown to clients in production mode.
func (e *Error) Wrap(cause error) *Error {
	e.cause = cause
	return e
}

// WithMessage replaces the client-facing message.
func (e *Error) WithMessage(format string, args ...interface{}) *Error {
	e.Message = fmt.Sprintf(format, args...)
	return e
}

// WithHint replaces the hint.
func (e *Error) WithHint(format string, args ...interface{}) *Error {
	e.Hint = fmt.Sprintf(format, args...)
	return e
}

// WithMeta sets a metadata entry. Empty values are ignored.
func (e *Error) WithMeta(key, value string) *Error {
	if value == "" {
		return e
	}
	if e.Metadata == nil {
		e.Metadata = map[string]string{}
	}
	e.Metadata[key] = value
	return e
}

// WithMetaIfMissing sets a metadata entry unless it is already set. Use it when
// adding location information to an error that came from further down the call chain.
func (e *Error) WithMetaIfMissing(key, value string) *Error {
	if _, ok := e.Metadata[key]; ok {
		return e
	}
	return e.WithMeta(key, value)
}

// WithField sets metadata.field.
func (e *Error) WithField(field string) *Error { return e.WithMeta(MetaField, field) }

// WithFunction sets metadata.function (the display name of the function, if not already set).
func (e *Error) WithFunction(name string) *Error { return e.WithMetaIfMissing(MetaFunction, name) }

// WithDependency sets metadata.dependency (if not already set).
func (e *Error) WithDependency(dep string) *Error {
	return e.WithMetaIfMissing(MetaDependency, dep)
}

// WithWorkflow sets metadata.workflow_id and metadata.workflow_run_id (if not already set).
func (e *Error) WithWorkflow(workflowId, workflowRunId string) *Error {
	return e.WithMetaIfMissing(MetaWorkflowId, workflowId).WithMetaIfMissing(MetaWorkflowRunId, workflowRunId)
}

// WithNode sets metadata.node_id and metadata.node_name (if not already set).
func (e *Error) WithNode(nodeId, nodeName string) *Error {
	return e.WithMetaIfMissing(MetaNodeId, nodeId).WithMetaIfMissing(MetaNodeName, nodeName)
}

// WithRetryable overrides the retryable flag.
func (e *Error) WithRetryable(retryable bool) *Error {
	e.Retryable = retryable
	return e
}

// MarkReported marks the error as already logged. Use it for errors restored from a
// response this process created itself, so Report does not log them twice.
func (e *Error) MarkReported() *Error {
	e.reported = true
	return e
}

// Terminating marks that the workflow run ended because of this error.
func (e *Error) Terminating() *Error {
	e.RunTerminated = true
	return e
}

// HTTPStatus returns the HTTP status code of the error.
func (e *Error) HTTPStatus() int {
	return HTTPStatusFromCode(e.Status)
}

// WebSocketCloseCode returns the WebSocket close code to use when closing a connection because of this error.
func (e *Error) WebSocketCloseCode() int {
	return WebSocketCloseCodeFromCode(e.Status)
}

// Is reports whether the target is an *Error with the same reason. It enables errors.Is(err, apierror.New(reason)).
func (e *Error) Is(target error) bool {
	var t *Error
	if errors.As(target, &t) {
		return t.Reason == e.Reason
	}
	return false
}

// As returns the first *Error in the chain of err.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// HasReason reports whether err is an *Error with the given reason.
func HasReason(err error, reason Reason) bool {
	e, ok := As(err)
	return ok && e.Reason == reason
}

// Classify returns err as an *Error. If err is not already classified, it is wrapped
// into a new error with the fallback reason. Returns nil if err is nil.
func Classify(err error, fallback Reason) *Error {
	if err == nil {
		return nil
	}
	if e, ok := As(err); ok {
		return e
	}
	return New(fallback).Wrap(err)
}

// FromPanic returns the *Error carried by a recovered panic value, or nil if the value is not classified.
func FromPanic(r interface{}) *Error {
	switch v := r.(type) {
	case nil:
		return nil
	case *Error:
		return v
	case error:
		if e, ok := As(v); ok {
			return e
		}
	case *sharedtypes.ErrorResponse:
		if v != nil && v.Reason != "" {
			return FromResponse(v)
		}
	case sharedtypes.ErrorResponse:
		if v.Reason != "" {
			return FromResponse(&v)
		}
	}
	return nil
}

// ClassifyPanic returns the *Error carried by a recovered panic value, or a new error
// with the fallback reason that wraps the panic value as its cause.
func ClassifyPanic(r interface{}, fallback Reason) *Error {
	if e := FromPanic(r); e != nil {
		return e
	}
	if err, ok := r.(error); ok {
		return New(fallback).Wrap(err)
	}
	return New(fallback).Wrap(fmt.Errorf("%v", r))
}

///////////////////////////////////
// Wire format
///////////////////////////////////

// Response serializes the error into the wire format. The debug text is included only if includeDebug is true.
//
// Product faults (problems only the product team can fix) always carry the generic
// message and hint of their reason; a more specific message is moved to metadata.detail,
// so that it reaches support without confusing users.
func (e *Error) Response(includeDebug bool) *sharedtypes.ErrorResponse {
	resp := &sharedtypes.ErrorResponse{
		Code:          e.HTTPStatus(),
		Status:        StatusName(e.Status),
		Reason:        string(e.Reason),
		Message:       e.Message,
		Hint:          e.Hint,
		Retryable:     e.Retryable,
		RunTerminated: e.RunTerminated,
		ErrorId:       e.ErrorId,
	}
	if len(e.Metadata) > 0 {
		resp.Metadata = make(map[string]string, len(e.Metadata))
		for k, v := range e.Metadata {
			resp.Metadata[k] = v
		}
	}
	if info, known := Info(e.Reason); known && info.ProductFault {
		if e.Message != "" && e.Message != info.Message {
			if resp.Metadata == nil {
				resp.Metadata = map[string]string{}
			}
			if _, set := resp.Metadata[MetaDetail]; !set {
				resp.Metadata[MetaDetail] = e.Message
			}
		}
		resp.Message = info.Message
		resp.Hint = info.Hint
	}
	if includeDebug {
		resp.Debug = truncate(e.Debug(), maxDebugLength)
	}
	return resp
}

// FromResponse restores an *Error from the wire format. Responses without a reason
// (legacy format) are classified as DEPENDENCY_ERROR. Returns nil if resp is nil.
func FromResponse(resp *sharedtypes.ErrorResponse) *Error {
	if resp == nil {
		return nil
	}
	if resp.Reason == "" {
		return New(DependencyError).Wrap(fmt.Errorf("legacy error response (code %d): %s", resp.Code, resp.Message))
	}
	e := &Error{
		Status:        StatusFromName(resp.Status),
		Reason:        Reason(resp.Reason),
		Message:       resp.Message,
		Hint:          resp.Hint,
		Retryable:     resp.Retryable,
		RunTerminated: resp.RunTerminated,
		ErrorId:       resp.ErrorId,
		upstream:      resp.Debug,
	}
	if e.Status == codes.Unknown {
		info, _ := Info(e.Reason)
		e.Status = info.Status
	}
	if len(resp.Metadata) > 0 {
		e.Metadata = make(map[string]string, len(resp.Metadata))
		for k, v := range resp.Metadata {
			e.Metadata[k] = v
		}
	}
	return e
}

///////////////////////////////////
// Reporting
///////////////////////////////////

// logError is the logging hook; replaced in tests.
var logError = func(ctx *logging.ContextMap, format string, args ...interface{}) {
	defer func() { _ = recover() }() // the logger may not be initialized (tests, early startup)
	if ctx == nil {
		ctx = &logging.ContextMap{}
	}
	logging.Log.Errorf(ctx, format, args...)
}

// logWarn is the logging hook for errors caused by the client; replaced in tests.
var logWarn = func(ctx *logging.ContextMap, format string, args ...interface{}) {
	defer func() { _ = recover() }() // the logger may not be initialized (tests, early startup)
	if ctx == nil {
		ctx = &logging.ContextMap{}
	}
	logging.Log.Warnf(ctx, format, args...)
}

// clientStatuses are the statuses of errors caused by the client (its request,
// credentials or usage) rather than by the server.
var clientStatuses = map[codes.Code]bool{
	codes.InvalidArgument:   true,
	codes.NotFound:          true,
	codes.AlreadyExists:     true,
	codes.PermissionDenied:  true,
	codes.Unauthenticated:   true,
	codes.Aborted:           true,
	codes.Canceled:          true,
	codes.OutOfRange:        true,
	codes.ResourceExhausted: true,
}

// IsClientError reports whether an error was caused by the client and not by the
// server: its status is a client status and it is not a product fault. Such errors
// are logged as warnings, all others as errors.
func IsClientError(e *Error) bool {
	if e == nil {
		return false
	}
	if info, known := Info(e.Reason); known && info.ProductFault {
		return false
	}
	return clientStatuses[e.Status]
}

// productionMode reports whether the global config enables production mode.
func productionMode() bool {
	return config.GlobalConfig != nil && config.GlobalConfig.PRODUCTION_MODE
}

// Report classifies err (unclassified errors become INTERNAL_ERROR), assigns an
// error_id if it has none, and logs the full error with the error_id once: as
// warning if the client caused it (see IsClientError), otherwise as error.
// Returns nil if err is nil.
func Report(ctx *logging.ContextMap, err error) *Error {
	if err == nil {
		return nil
	}
	e := Classify(err, InternalError)
	if e.ErrorId == "" {
		e.ErrorId = uuid.NewString()
	}
	if !e.reported {
		e.reported = true
		log := logError
		if IsClientError(e) {
			log = logWarn
		}
		log(ctx, "error_id=%s status=%s reason=%s metadata=%s: %s",
			e.ErrorId, StatusName(e.Status), e.Reason, formatMetadata(e.Metadata), e.Error())
	}
	return e
}

// ToClient is the only way an error should be turned into a client-facing response.
// It reports the error (see Report) and serializes it; the debug text is included
// only when production mode is off.
func ToClient(ctx *logging.ContextMap, err error) *sharedtypes.ErrorResponse {
	e := Report(ctx, err)
	if e == nil {
		return nil
	}
	return e.Response(!productionMode())
}

// ToInternal reports the error and serializes it including the debug text. Use it
// for responses between internal services; the client-facing service sanitizes them.
func ToInternal(ctx *logging.ContextMap, err error) *sharedtypes.ErrorResponse {
	e := Report(ctx, err)
	if e == nil {
		return nil
	}
	return e.Response(true)
}

// ClientText renders a client-facing error as a single line of text, for
// interfaces that can only carry text (for example MCP text content).
func ClientText(resp *sharedtypes.ErrorResponse) string {
	if resp == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(resp.Message)
	if resp.Hint != "" {
		b.WriteString(" ")
		b.WriteString(resp.Hint)
	}
	b.WriteString(" (reason: ")
	b.WriteString(resp.Reason)
	if resp.ErrorId != "" {
		b.WriteString(", error_id: ")
		b.WriteString(resp.ErrorId)
	}
	b.WriteString(")")
	return b.String()
}

func formatMetadata(m map[string]string) string {
	if len(m) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+m[k])
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
