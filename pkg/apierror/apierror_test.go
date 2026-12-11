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
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ansys/snps-ai-sharedtypes/pkg/config"
	"github.com/ansys/snps-ai-sharedtypes/pkg/logging"
	"github.com/ansys/snps-ai-sharedtypes/pkg/sharedtypes"
)

// captureLogs replaces the logging hook for the duration of a test.
func captureLogs(t *testing.T) *[]string {
	t.Helper()
	logs := &[]string{}
	originalError, originalWarn := logError, logWarn
	logError = func(_ *logging.ContextMap, format string, args ...interface{}) {
		*logs = append(*logs, "ERROR "+fmt.Sprintf(format, args...))
	}
	logWarn = func(_ *logging.ContextMap, format string, args ...interface{}) {
		*logs = append(*logs, "WARN "+fmt.Sprintf(format, args...))
	}
	t.Cleanup(func() { logError, logWarn = originalError, originalWarn })
	return logs
}

func setProductionMode(t *testing.T, production bool) {
	t.Helper()
	original := config.GlobalConfig
	config.GlobalConfig = &config.Config{PRODUCTION_MODE: production}
	t.Cleanup(func() { config.GlobalConfig = original })
}

func TestCatalogIsConsistent(t *testing.T) {
	upperSnake := regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`)
	seen := map[Reason]bool{}
	for _, info := range Catalog() {
		assert.False(t, seen[info.Reason], "duplicate reason %s", info.Reason)
		seen[info.Reason] = true
		assert.Regexp(t, upperSnake, string(info.Reason))
		assert.NotEmpty(t, info.Message, info.Reason)
		assert.NotEmpty(t, info.Check, info.Reason)
		assert.NotContains(t, info.Message+info.Hint, "metadata.", "client texts of %s must not refer to metadata keys", info.Reason)
		if info.ProductFault {
			assert.Equal(t, productFaultHint, info.Hint, info.Reason)
		}
		assert.NotEmpty(t, info.Description, info.Reason)
		assert.NotEmpty(t, info.Area, info.Reason)
		assert.NotEqual(t, codes.OK, info.Status, info.Reason)
		assert.True(t, strings.HasSuffix(info.Message, "."), "message of %s must be a sentence", info.Reason)
	}
}

func TestNewUsesCatalogDefaults(t *testing.T) {
	e := New(LlmRateLimited)
	assert.Equal(t, codes.ResourceExhausted, e.Status)
	assert.True(t, e.Retryable)
	assert.Equal(t, http.StatusTooManyRequests, e.HTTPStatus())
	assert.Equal(t, WebSocketCloseTryAgainLater, e.WebSocketCloseCode())

	unknown := New(Reason("NOT_IN_CATALOG"))
	assert.Equal(t, codes.Internal, unknown.Status)
}

func TestHTTPStatusMapping(t *testing.T) {
	cases := map[Reason]int{
		InvalidRequest:          400,
		ApiKeyInvalid:           401,
		AccessDenied:            403,
		WorkflowNotFound:        404,
		WorkflowAlreadyExists:   409,
		SessionLimitReached:     429,
		InternalError:           500,
		DependencyUnavailable:   503,
		LlmTimeout:              504,
		FeatureDisabled:         400,
		FunctionExecutionFailed: 500,
	}
	for reason, want := range cases {
		assert.Equal(t, want, New(reason).HTTPStatus(), reason)
	}
}

func TestErrorChainAndClassify(t *testing.T) {
	inner := New(WorkflowNotFound).WithMeta(MetaWorkflowId, "wf-1")
	wrapped := fmt.Errorf("while starting: %w", inner)

	e, ok := As(wrapped)
	require.True(t, ok)
	assert.Equal(t, WorkflowNotFound, e.Reason)
	assert.True(t, HasReason(wrapped, WorkflowNotFound))
	assert.True(t, errors.Is(wrapped, New(WorkflowNotFound)))

	plain := errors.New("boom")
	classified := Classify(plain, FunctionExecutionFailed)
	assert.Equal(t, FunctionExecutionFailed, classified.Reason)
	assert.ErrorIs(t, classified, plain)
	assert.Nil(t, Classify(nil, InternalError))
}

func TestMetadataHelpersDoNotOverwriteInnerLocation(t *testing.T) {
	e := New(FunctionExecutionFailed).WithFunction("inner function")
	_ = e.WithFunction("outer function").WithNode("node-1", "").WithWorkflow("wf", "run")
	assert.Equal(t, "inner function", e.Metadata[MetaFunction])
	assert.Equal(t, "node-1", e.Metadata[MetaNodeId])
	assert.Equal(t, "wf", e.Metadata[MetaWorkflowId])
	assert.Equal(t, "run", e.Metadata[MetaWorkflowRunId])
	_, hasNodeName := e.Metadata[MetaNodeName]
	assert.False(t, hasNodeName, "empty values must not be stored")
}

func TestResponseRoundTrip(t *testing.T) {
	e := Newf(LlmRateLimited, "Azure OpenAI rate limit reached.").
		WithMeta(MetaProvider, "Azure OpenAI").
		WithMeta(MetaRetryAfterSeconds, "20").
		Terminating().
		Wrap(errors.New("raw provider body"))
	e.ErrorId = "id-1"

	resp := e.Response(true)
	assert.Equal(t, 429, resp.Code)
	assert.Equal(t, "RESOURCE_EXHAUSTED", resp.Status)
	assert.Equal(t, "LLM_RATE_LIMITED", resp.Reason)
	assert.True(t, resp.Retryable)
	assert.True(t, resp.RunTerminated)
	assert.Equal(t, "raw provider body", resp.Debug)

	restored := FromResponse(resp)
	assert.Equal(t, e.Status, restored.Status)
	assert.Equal(t, e.Reason, restored.Reason)
	assert.Equal(t, e.Message, restored.Message)
	assert.Equal(t, e.Metadata, restored.Metadata)
	assert.Equal(t, "id-1", restored.ErrorId)
	assert.Equal(t, "raw provider body", restored.Debug())

	assert.Empty(t, e.Response(false).Debug)
}

func TestResponseJSONFieldNames(t *testing.T) {
	data, err := json.Marshal(New(MissingField).WithField("input").Response(false))
	require.NoError(t, err)
	var m map[string]interface{}
	require.NoError(t, json.Unmarshal(data, &m))
	for _, key := range []string{"code", "status", "reason", "message", "hint", "metadata", "retryable", "run_terminated"} {
		assert.Contains(t, m, key)
	}
	assert.NotContains(t, m, "debug")
}

func TestFromResponseLegacy(t *testing.T) {
	e := FromResponse(&sharedtypes.ErrorResponse{Code: 4, Message: "old style"})
	assert.Equal(t, DependencyError, e.Reason)
	assert.Contains(t, e.Debug(), "old style")
	assert.Nil(t, FromResponse(nil))
}

func TestGRPCRoundTrip(t *testing.T) {
	setProductionMode(t, false)
	e := New(LlmTimeout).
		WithFunction("Ansys GPT search").
		WithHint("Check the inputs.").
		Wrap(errors.New("index out of range"))
	e.ErrorId = "id-2"

	// grpc-go converts returned errors via GRPCStatus.
	st, ok := status.FromError(e)
	require.True(t, ok)

	assert.Equal(t, codes.DeadlineExceeded, st.Code())

	restored := FromGRPC(st.Err(), DepFunctionRuntime, DependencyError)
	assert.Equal(t, LlmTimeout, restored.Reason)
	assert.Equal(t, "Ansys GPT search", restored.Metadata[MetaFunction])
	assert.Equal(t, "Check the inputs.", restored.Hint)
	assert.Equal(t, "id-2", restored.ErrorId)
	assert.Contains(t, restored.Debug(), "index out of range")
	_, leaked := restored.Metadata[grpcKeyDebug]
	assert.False(t, leaked, "reserved keys must not end up in metadata")
}

func TestGRPCStatusOmitsDebugInProduction(t *testing.T) {
	setProductionMode(t, true)
	e := New(InternalError).Wrap(errors.New("secret detail"))
	restored := FromGRPC(e.GRPCStatus().Err(), "", InternalError)
	assert.Empty(t, restored.Debug())
}

func TestFromGRPCUnclassified(t *testing.T) {
	cases := []struct {
		code codes.Code
		want Reason
	}{
		{codes.Unavailable, DependencyUnavailable},
		{codes.DeadlineExceeded, DependencyTimeout},
		{codes.Canceled, Cancelled},
		{codes.Unauthenticated, ServerMisconfigured},
		{codes.Unknown, FunctionExecutionFailed},
	}
	for _, c := range cases {
		e := FromGRPC(status.Error(c.code, "x"), DepFunctionRuntime, FunctionExecutionFailed)
		assert.Equal(t, c.want, e.Reason, c.code)
	}
	assert.Equal(t, DepFunctionRuntime, FromGRPC(status.Error(codes.Unavailable, "x"), DepFunctionRuntime, InternalError).Metadata[MetaDependency])
	assert.Nil(t, FromGRPC(nil, "", InternalError))
}

func TestFromHTTP(t *testing.T) {
	structured, _ := json.Marshal(HTTPBody{Error: New(WorkflowNotFound).Response(false)})
	assert.Equal(t, WorkflowNotFound, FromHTTP(404, structured, DepKnowledgeWiki, DependencyError).Reason)

	fastapi := []byte(`{"detail": {"reason": "INVALID_REQUEST", "message": "bad"}}`)
	fromFastapi := FromHTTP(400, fastapi, DepFunctionRuntime, DependencyError)
	assert.Equal(t, InvalidRequest, fromFastapi.Reason)
	assert.Equal(t, codes.InvalidArgument, fromFastapi.Status, "status falls back to the catalog")

	cases := map[int]Reason{
		401: ServerMisconfigured,
		403: ServerMisconfigured,
		408: DependencyTimeout,
		429: DependencyUnavailable,
		503: DependencyUnavailable,
		504: DependencyTimeout,
		500: DependencyError,
		404: DependencyError,
	}
	for code, want := range cases {
		e := FromHTTP(code, []byte(`{"error":"key not found"}`), DepConversationStorage, DependencyError)
		assert.Equal(t, want, e.Reason, code)
		assert.Equal(t, DepConversationStorage, e.Metadata[MetaDependency])
		assert.Contains(t, e.Debug(), "key not found")
	}
}

func TestFromTransport(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	assert.Equal(t, DependencyUnavailable, FromTransport(refused, DepLlm, DependencyError).Reason)
	assert.Equal(t, DependencyTimeout, FromTransport(context.DeadlineExceeded, DepLlm, DependencyError).Reason)
	assert.Equal(t, Cancelled, FromTransport(fmt.Errorf("x: %w", context.Canceled), DepLlm, DependencyError).Reason)
	assert.Equal(t, DependencyError, FromTransport(errors.New("weird"), DepLlm, DependencyError).Reason)
}

func TestClassifyPanic(t *testing.T) {
	typed := New(LlmRateLimited)
	assert.Same(t, typed, ClassifyPanic(typed, InternalError))
	assert.Same(t, typed, ClassifyPanic(fmt.Errorf("w: %w", typed), InternalError))

	resp := New(LlmQuotaExceeded).Response(true)
	assert.Equal(t, LlmQuotaExceeded, ClassifyPanic(resp, InternalError).Reason)
	assert.Equal(t, LlmQuotaExceeded, ClassifyPanic(*resp, InternalError).Reason)

	fromString := ClassifyPanic("index out of range", FunctionExecutionFailed)
	assert.Equal(t, FunctionExecutionFailed, fromString.Reason)
	assert.Contains(t, fromString.Debug(), "index out of range")
	assert.Nil(t, FromPanic("plain"))
}

func TestToClientSanitizesInProduction(t *testing.T) {
	logs := captureLogs(t)
	setProductionMode(t, true)

	resp := ToClient(nil, errors.New("kvdb at 10.0.0.1 refused connection"))
	assert.Equal(t, "INTERNAL_ERROR", resp.Reason)
	assert.Equal(t, 500, resp.Code)
	assert.Equal(t, "An unexpected error occurred.", resp.Message)
	assert.Empty(t, resp.Debug)
	require.NotEmpty(t, resp.ErrorId)

	require.Len(t, *logs, 1)
	assert.Contains(t, (*logs)[0], resp.ErrorId)
	assert.Contains(t, (*logs)[0], "10.0.0.1", "the full cause must be in the logs")
}

func TestToClientIncludesDebugInDevelopment(t *testing.T) {
	captureLogs(t)
	setProductionMode(t, false)
	resp := ToClient(nil, New(FunctionExecutionFailed).Wrap(errors.New("nil pointer")))
	assert.Equal(t, "nil pointer", resp.Debug)
}

func TestReportLogsOnceAndKeepsErrorId(t *testing.T) {
	logs := captureLogs(t)
	e := New(WorkflowNotFound)
	first := Report(nil, e)
	second := Report(nil, e)
	assert.Equal(t, first.ErrorId, second.ErrorId)
	assert.Len(t, *logs, 1)

	upstream := New(LlmTimeout)
	upstream.ErrorId = "from-llm-service"
	assert.Equal(t, "from-llm-service", Report(nil, upstream).ErrorId)
	assert.Nil(t, Report(nil, nil))
	assert.Nil(t, ToClient(nil, nil))
}

func TestClientText(t *testing.T) {
	resp := New(SessionNotFound).Response(false)
	resp.ErrorId = "abc"
	assert.Equal(t,
		"The session has ended. Start a new session. (reason: SESSION_NOT_FOUND, error_id: abc)",
		ClientText(resp))
	assert.Empty(t, ClientText(nil))
}

func TestStatusNames(t *testing.T) {
	for code := codes.OK; code <= codes.Unauthenticated; code++ {
		assert.Equal(t, code, StatusFromName(StatusName(code)))
	}
	assert.Equal(t, codes.Unknown, StatusFromName("NOPE"))
}

func TestStreamErrorChunkRoundTrip(t *testing.T) {
	captureLogs(t)
	chunk := StreamErrorChunk(nil, New(LlmRateLimited).WithMeta(MetaProvider, "Anthropic"))
	assert.True(t, IsStreamError(chunk))

	e, ok := ParseStreamError(chunk, FunctionExecutionFailed)
	require.True(t, ok)
	assert.Equal(t, LlmRateLimited, e.Reason)
	assert.Equal(t, "Anthropic", e.Metadata[MetaProvider])
	assert.NotEmpty(t, e.ErrorId)

	legacy, ok := ParseStreamError("$&$error$&$:$&$rpc error: code = Unknown desc = boom$&$", FunctionExecutionFailed)
	require.True(t, ok)
	assert.Equal(t, FunctionExecutionFailed, legacy.Reason)
	assert.Contains(t, legacy.Debug(), "boom")

	_, ok = ParseStreamError("regular chunk", FunctionExecutionFailed)
	assert.False(t, ok)
	assert.False(t, IsStreamError("regular chunk"))
}

func TestProductFaultHidesSpecificMessage(t *testing.T) {
	e := Newf(FunctionExecutionFailed, "The function returned a value for output 'x' that is not of type string.").
		WithHint("Check the inputs of the function.").
		WithFunction("Ansys GPT search")

	resp := e.Response(false)
	assert.Equal(t, workflowFaultMessage, resp.Message)
	assert.Equal(t, productFaultHint, resp.Hint)
	assert.Equal(t, "The function returned a value for output 'x' that is not of type string.", resp.Metadata[MetaDetail])
	assert.Equal(t, "Ansys GPT search", resp.Metadata[MetaFunction])

	// idempotent across service hops
	again := FromResponse(resp).Response(false)
	assert.Equal(t, resp.Message, again.Message)
	assert.Equal(t, resp.Metadata[MetaDetail], again.Metadata[MetaDetail])

	// the default message adds no detail
	assert.NotContains(t, New(InternalError).Response(false).Metadata, MetaDetail)
}

func TestUserFixableErrorKeepsSpecificMessage(t *testing.T) {
	resp := Newf(LlmModelNotFound, "Azure OpenAI: the model or deployment was not found (HTTP 404).").Response(false)
	assert.Equal(t, "Azure OpenAI: the model or deployment was not found (HTTP 404).", resp.Message)
	assert.NotContains(t, resp.Metadata, MetaDetail)
}

func TestReportLogLevel(t *testing.T) {
	cases := []struct {
		reason Reason
		level  string
	}{
		{MissingField, "WARN"},
		{InvalidRequest, "WARN"},
		{WorkflowNotFound, "WARN"},
		{ApiKeyInvalid, "WARN"},
		{TokenExpired, "WARN"},
		{LlmRateLimited, "WARN"},
		{LlmContextLengthExceeded, "WARN"},
		{Cancelled, "WARN"},
		{InternalError, "ERROR"},
		{FunctionExecutionFailed, "ERROR"},
		{WorkflowDefinitionInvalid, "ERROR"},
		{ServerMisconfigured, "ERROR"},
		{LlmProviderAuthFailed, "ERROR"},
		{DependencyUnavailable, "ERROR"},
		{AuthMisconfigured, "ERROR"},
	}
	for _, c := range cases {
		logs := captureLogs(t)
		Report(nil, New(c.reason))
		require.Len(t, *logs, 1, c.reason)
		assert.True(t, strings.HasPrefix((*logs)[0], c.level+" "), "%s should be logged as %s: %s", c.reason, c.level, (*logs)[0])
	}
}
