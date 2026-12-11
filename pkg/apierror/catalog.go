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

import "google.golang.org/grpc/codes"

// Reason is a stable, machine-readable UPPER_SNAKE identifier of an error.
// Clients should branch on the reason, never on the message text.
type Reason string

// Reasons. Every reason must be registered in the catalog below.
const (
	// Request
	InvalidRequest       Reason = "INVALID_REQUEST"
	MissingField         Reason = "MISSING_FIELD"
	UnknownMessageType   Reason = "UNKNOWN_MESSAGE_TYPE"
	UnknownInstructionId Reason = "UNKNOWN_INSTRUCTION_ID"
	OperationNotAllowed  Reason = "OPERATION_NOT_ALLOWED"

	// Authentication and authorization
	ApiKeyInvalid           Reason = "API_KEY_INVALID"
	TokenMissing            Reason = "TOKEN_MISSING"
	TokenInvalid            Reason = "TOKEN_INVALID"
	TokenExpired            Reason = "TOKEN_EXPIRED"
	AccessDenied            Reason = "ACCESS_DENIED"
	AuthProviderUnavailable Reason = "AUTH_PROVIDER_UNAVAILABLE"
	AuthMisconfigured       Reason = "AUTH_MISCONFIGURED"

	// Workflows and sessions
	WorkflowNotFound      Reason = "WORKFLOW_NOT_FOUND"
	WorkflowRunNotFound   Reason = "WORKFLOW_RUN_NOT_FOUND"
	SnapshotNotFound      Reason = "SNAPSHOT_NOT_FOUND"
	SessionNotFound       Reason = "SESSION_NOT_FOUND"
	WorkflowRunEnded      Reason = "WORKFLOW_RUN_ENDED"
	SessionBusy           Reason = "SESSION_BUSY"
	SessionLimitReached   Reason = "SESSION_LIMIT_REACHED"
	WorkflowLocked        Reason = "WORKFLOW_LOCKED"
	WorkflowAlreadyExists Reason = "WORKFLOW_ALREADY_EXISTS"
	ResourceNotFound      Reason = "RESOURCE_NOT_FOUND"

	// Workflow definition
	WorkflowDefinitionInvalid Reason = "WORKFLOW_DEFINITION_INVALID"
	FunctionNotFound          Reason = "FUNCTION_NOT_FOUND"
	BinaryNotFound            Reason = "BINARY_NOT_FOUND"
	TypeMismatch              Reason = "TYPE_MISMATCH"

	// Features and server configuration
	FeatureDisabled     Reason = "FEATURE_DISABLED"
	ServerMisconfigured Reason = "SERVER_MISCONFIGURED"

	// Dependencies
	DependencyUnavailable Reason = "DEPENDENCY_UNAVAILABLE"
	DependencyTimeout     Reason = "DEPENDENCY_TIMEOUT"
	DependencyError       Reason = "DEPENDENCY_ERROR"

	// LLM provider
	LlmProviderAuthFailed    Reason = "LLM_PROVIDER_AUTH_FAILED"
	LlmModelNotFound         Reason = "LLM_MODEL_NOT_FOUND"
	LlmRateLimited           Reason = "LLM_RATE_LIMITED"
	LlmQuotaExceeded         Reason = "LLM_QUOTA_EXCEEDED"
	LlmContextLengthExceeded Reason = "LLM_CONTEXT_LENGTH_EXCEEDED"
	LlmContentFiltered       Reason = "LLM_CONTENT_FILTERED"
	LlmRequestRejected       Reason = "LLM_REQUEST_REJECTED"
	LlmTimeout               Reason = "LLM_TIMEOUT"
	LlmProviderUnavailable   Reason = "LLM_PROVIDER_UNAVAILABLE"

	// Execution
	FunctionExecutionFailed Reason = "FUNCTION_EXECUTION_FAILED"
	CodeExecutionFailed     Reason = "CODE_EXECUTION_FAILED"
	ToolCallFailed          Reason = "TOOL_CALL_FAILED"
	WorkflowTimeout         Reason = "WORKFLOW_TIMEOUT"
	Cancelled               Reason = "CANCELLED"

	// Fallback
	InternalError Reason = "INTERNAL_ERROR"
)

// Area groups reasons for documentation purposes.
type Area string

const (
	AreaRequest    Area = "Request"
	AreaAuth       Area = "Authentication and authorization"
	AreaWorkflow   Area = "Workflows and sessions"
	AreaDefinition Area = "Workflow definition"
	AreaConfig     Area = "Features and server configuration"
	AreaDependency Area = "Dependencies"
	AreaLlm        Area = "LLM provider"
	AreaExecution  Area = "Execution"
	AreaInternal   Area = "Internal"
)

// ReasonInfo describes a reason: its canonical status, the default client-facing
// message and hint, and the documentation text.
type ReasonInfo struct {
	Reason      Reason
	Area        Area
	Status      codes.Code
	Retryable   bool
	Message     string // default client-facing message
	Hint        string // default hint on what to check or how to fix it
	Description string // documentation: when the error occurs
}

// catalog is the single source of truth for all reasons. The order is the order used in the documentation.
var catalog = []ReasonInfo{
	// Request
	{InvalidRequest, AreaRequest, codes.InvalidArgument, false,
		"The request is malformed.",
		"Check that the request is valid JSON and matches the documented message format.",
		"The request could not be parsed or contains invalid values."},
	{MissingField, AreaRequest, codes.InvalidArgument, false,
		"A required field is missing or empty.",
		"Set the field named in metadata.field.",
		"A mandatory request field is missing or empty. The field name is in ``metadata.field``."},
	{UnknownMessageType, AreaRequest, codes.InvalidArgument, false,
		"The message type is not supported.",
		"Use one of the documented message types.",
		"The ``type`` of a client request is not known to the server."},
	{UnknownInstructionId, AreaRequest, codes.NotFound, false,
		"The instruction ID does not match any open request.",
		"Reply only to instructions that are still open; the instruction may already have been answered or expired.",
		"A reply references an ``instruction_id`` for which no request (approval, tool validation, chat interface) is open."},
	{OperationNotAllowed, AreaRequest, codes.FailedPrecondition, false,
		"The operation is not allowed in the current state.",
		"",
		"The request is valid but not allowed for this workflow or in the current state, for example code execution on a chat interface that does not allow it, or an invalid approval option."},

	// Auth
	{ApiKeyInvalid, AreaAuth, codes.Unauthenticated, false,
		"The API key is missing or invalid.",
		"Check the API key configured in the client.",
		"The API key sent by the client is missing or does not match the configured key."},
	{TokenMissing, AreaAuth, codes.Unauthenticated, false,
		"An access token is required but none was provided.",
		"Send a valid access token with the request.",
		"The workflow requires token authentication but no token was sent."},
	{TokenInvalid, AreaAuth, codes.Unauthenticated, false,
		"The access token is invalid.",
		"Sign in again to obtain a new token.",
		"The access token could not be verified (bad signature, wrong issuer or audience, malformed)."},
	{TokenExpired, AreaAuth, codes.Unauthenticated, false,
		"The access token has expired.",
		"Sign in again to obtain a new token.",
		"The access token is expired."},
	{AccessDenied, AreaAuth, codes.PermissionDenied, false,
		"You do not have access to this workflow.",
		"Ask an administrator to grant access.",
		"The caller is authenticated but not allowed to use the requested workflow."},
	{AuthProviderUnavailable, AreaAuth, codes.Unavailable, true,
		"The identity provider could not be reached.",
		"Retry later. If the problem persists, check the network connection to the identity provider.",
		"The token could not be verified because the identity provider (for example the JWKS endpoint) is unreachable."},
	{AuthMisconfigured, AreaAuth, codes.Internal, false,
		"Authentication is not configured correctly on the server.",
		"Ask an administrator to check the authentication settings of the server.",
		"The server's authentication configuration is incomplete or invalid. Details are only in the server logs."},

	// Workflows and sessions
	{WorkflowNotFound, AreaWorkflow, codes.NotFound, false,
		"The workflow does not exist.",
		"Check the workflow ID; list the available workflows to find the right one.",
		"No workflow with the given ID is deployed on the server."},
	{WorkflowRunNotFound, AreaWorkflow, codes.NotFound, false,
		"The workflow run does not exist.",
		"Check the workflow run ID.",
		"No stored workflow run with the given ID exists."},
	{SnapshotNotFound, AreaWorkflow, codes.NotFound, false,
		"The snapshot does not exist.",
		"Check the snapshot ID.",
		"No snapshot with the given ID exists for this workflow run."},
	{SessionNotFound, AreaWorkflow, codes.NotFound, false,
		"The session does not exist.",
		"The session may have ended or timed out; start a new one.",
		"No active session with the given ID exists (MCP)."},
	{WorkflowRunEnded, AreaWorkflow, codes.FailedPrecondition, false,
		"The workflow run has ended.",
		"Start a new workflow run.",
		"The request was sent to a workflow run that has already ended."},
	{SessionBusy, AreaWorkflow, codes.Aborted, true,
		"Another request is still being processed for this session.",
		"Wait for the running request to finish, then retry.",
		"A concurrent request is already running for the same session."},
	{SessionLimitReached, AreaWorkflow, codes.ResourceExhausted, true,
		"The maximum number of concurrent sessions has been reached.",
		"End unused sessions or retry later.",
		"The server's limit of concurrent sessions is reached."},
	{WorkflowLocked, AreaWorkflow, codes.FailedPrecondition, false,
		"The workflow is locked and cannot be modified.",
		"",
		"A modification was requested for a locked workflow."},
	{WorkflowAlreadyExists, AreaWorkflow, codes.AlreadyExists, false,
		"A workflow with this name already exists.",
		"Choose a different name.",
		"A workflow or workflow file with the same name already exists."},
	{ResourceNotFound, AreaWorkflow, codes.NotFound, false,
		"The requested resource does not exist.",
		"Check the identifier in the request.",
		"A referenced resource (for example a function, binary or playground) does not exist. ``metadata.resource`` names the kind of resource."},

	// Workflow definition
	{WorkflowDefinitionInvalid, AreaDefinition, codes.FailedPrecondition, false,
		"The workflow definition is invalid.",
		"Check the workflow definition at the node named in metadata.node_id.",
		"The workflow definition is inconsistent, for example an unknown node type or broken node connections."},
	{FunctionNotFound, AreaDefinition, codes.FailedPrecondition, false,
		"A function used by the workflow is not available.",
		"Check that the function named in metadata.function exists in the deployed function version.",
		"A workflow node references a function that is not available on the server."},
	{BinaryNotFound, AreaDefinition, codes.FailedPrecondition, false,
		"A binary used by the workflow is not available.",
		"Check that the binary named in metadata.binary is uploaded.",
		"A workflow node references a binary that is not available on the server."},
	{TypeMismatch, AreaDefinition, codes.FailedPrecondition, false,
		"A value does not match the type expected by the workflow.",
		"Check the input or variable named in metadata.field at the node in metadata.node_id.",
		"A value passed between nodes, or a variable value set by the client, does not have the expected type."},

	// Features and server configuration
	{FeatureDisabled, AreaConfig, codes.FailedPrecondition, false,
		"This feature is not enabled on the server.",
		"Ask an administrator to enable the feature named in metadata.feature.",
		"The request needs a feature that is disabled in the server configuration, for example conversation history without a configured conversation storage."},
	{ServerMisconfigured, AreaConfig, codes.FailedPrecondition, false,
		"The server is not configured correctly for this request.",
		"Ask an administrator to check the setting named in metadata.config_key.",
		"A server setting needed for this request is missing or invalid, or internal services reject the server's credentials."},

	// Dependencies
	{DependencyUnavailable, AreaDependency, codes.Unavailable, true,
		"A required service is unavailable.",
		"Retry later. If the problem persists, check that the service named in metadata.dependency is running and reachable.",
		"A backend service needed for the request cannot be reached. ``metadata.dependency`` names the kind of service."},
	{DependencyTimeout, AreaDependency, codes.DeadlineExceeded, true,
		"A required service did not respond in time.",
		"Retry later. If the problem persists, check the load of the service named in metadata.dependency.",
		"A backend service needed for the request timed out."},
	{DependencyError, AreaDependency, codes.Internal, false,
		"A required service returned an error.",
		"Check the server logs using the error_id.",
		"A backend service needed for the request returned an unexpected error."},

	// LLM provider
	{LlmProviderAuthFailed, AreaLlm, codes.FailedPrecondition, false,
		"The LLM provider rejected the API key.",
		"Check the API key and permissions configured for the model.",
		"The LLM provider returned 401 or 403. The API key is invalid, expired or lacks permission."},
	{LlmModelNotFound, AreaLlm, codes.FailedPrecondition, false,
		"The configured model or deployment was not found at the LLM provider.",
		"Check the model name, deployment name and endpoint of the configured model.",
		"The LLM provider returned 404 for the configured model or deployment."},
	{LlmRateLimited, AreaLlm, codes.ResourceExhausted, true,
		"The LLM provider rate limit was reached.",
		"Retry later, or raise the rate limit of the deployment.",
		"The LLM provider returned 429 because of a rate limit. ``metadata.retry_after_seconds`` is set when the provider tells how long to wait."},
	{LlmQuotaExceeded, AreaLlm, codes.ResourceExhausted, false,
		"The LLM provider quota is exhausted.",
		"Check the billing and quota of the provider account.",
		"The quota or billing limit of the LLM provider account is exhausted."},
	{LlmContextLengthExceeded, AreaLlm, codes.InvalidArgument, false,
		"The request is too large for the model's context window.",
		"Shorten the input or the conversation history, or use a model with a larger context window.",
		"The prompt, including the conversation history, exceeds the model's context length."},
	{LlmContentFiltered, AreaLlm, codes.InvalidArgument, false,
		"The LLM provider's content filter blocked the request.",
		"Rephrase the request.",
		"The provider's content or safety filter blocked the prompt or the response."},
	{LlmRequestRejected, AreaLlm, codes.InvalidArgument, false,
		"The LLM provider rejected the request.",
		"Check the model options of the workflow.",
		"The LLM provider rejected the request as invalid (400, 413 or 422)."},
	{LlmTimeout, AreaLlm, codes.DeadlineExceeded, true,
		"The LLM provider did not respond in time.",
		"Retry later.",
		"The request to the LLM provider timed out."},
	{LlmProviderUnavailable, AreaLlm, codes.Unavailable, true,
		"The LLM provider is unavailable.",
		"Retry later. If the problem persists, check the endpoint and network access to the provider.",
		"The LLM provider is unreachable or returned a server error (5xx), or the TLS connection failed."},

	// Execution
	{FunctionExecutionFailed, AreaExecution, codes.Internal, false,
		"A workflow function failed.",
		"Check the inputs of the function named in metadata.function at the node in metadata.node_id.",
		"A function executed by a workflow node failed. ``metadata.function`` and ``metadata.node_id`` locate the failure."},
	{CodeExecutionFailed, AreaExecution, codes.FailedPrecondition, false,
		"The code execution failed.",
		"Check the executed code and its output.",
		"Code sent for execution could not be run or failed."},
	{ToolCallFailed, AreaExecution, codes.FailedPrecondition, false,
		"A tool call requested by the LLM failed.",
		"Check the tool named in metadata.tool.",
		"A tool call selected by the LLM could not be carried out, for example because the tool does not exist or the LLM returned too many tool calls."},
	{WorkflowTimeout, AreaExecution, codes.DeadlineExceeded, true,
		"The workflow did not respond in time.",
		"Retry, or increase the timeout if the workflow is expected to take longer.",
		"The workflow did not produce a response within the configured timeout."},
	{Cancelled, AreaExecution, codes.Canceled, false,
		"The request was cancelled.",
		"",
		"The request or workflow run was cancelled, usually because the client disconnected."},

	// Internal
	{InternalError, AreaInternal, codes.Internal, false,
		"An internal error occurred.",
		"Contact support and provide the error_id.",
		"An unexpected server error. Details are only in the server logs, under the ``error_id``."},
}

var catalogIndex = func() map[Reason]ReasonInfo {
	index := make(map[Reason]ReasonInfo, len(catalog))
	for _, info := range catalog {
		index[info.Reason] = info
	}
	return index
}()

// Catalog returns all registered reasons in documentation order.
func Catalog() []ReasonInfo {
	out := make([]ReasonInfo, len(catalog))
	copy(out, catalog)
	return out
}

// Info returns the catalog entry of a reason. Unknown reasons return the INTERNAL_ERROR entry and false.
func Info(reason Reason) (ReasonInfo, bool) {
	info, ok := catalogIndex[reason]
	if !ok {
		return catalogIndex[InternalError], false
	}
	return info, true
}
