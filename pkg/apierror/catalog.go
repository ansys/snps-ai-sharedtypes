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
	ConversationNotSaved  Reason = "CONVERSATION_NOT_SAVED"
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
	Reason    Reason
	Area      Area
	Status    codes.Code
	Retryable bool

	// ProductFault marks problems only the product team can fix (a broken workflow,
	// a failing function, an internal error). Clients always get the generic Message
	// and Hint for them; a more specific message moves to metadata.detail for support.
	ProductFault bool

	Message     string // default client-facing message, in plain language
	Hint        string // default client-facing hint: what the user or admin can do, in plain language
	Check       string // documentation for support: what to check, may refer to metadata keys
	Description string // documentation: when the error occurs
}

// Client-facing texts of product faults: the user cannot fix them, so they are generic.
const (
	workflowFaultMessage = "An error occurred in the AI workflow."
	internalFaultMessage = "An unexpected error occurred."
	productFaultHint     = "Try again. If the problem persists, contact support and provide the error ID."
)

// catalog is the single source of truth for all reasons. The order is the order used in the documentation.
var catalog = []ReasonInfo{
	// Request
	{
		Reason: InvalidRequest, Area: AreaRequest, Status: codes.InvalidArgument,
		Message:     "The request is not valid.",
		Hint:        "Check the request and try again.",
		Check:       "Check that the request is valid JSON and matches the documented message format; metadata.field names the invalid field if known.",
		Description: "The request could not be parsed or contains invalid values.",
	},
	{
		Reason: MissingField, Area: AreaRequest, Status: codes.InvalidArgument,
		Message:     "A required value is missing.",
		Hint:        "Fill in the missing value and try again.",
		Check:       "Set the field named in metadata.field.",
		Description: "A mandatory request field is missing or empty. The field name is in ``metadata.field``.",
	},
	{
		Reason: UnknownMessageType, Area: AreaRequest, Status: codes.InvalidArgument,
		Message:     "The request type is not supported.",
		Hint:        "Update the client application.",
		Check:       "Use one of the documented message types; metadata.field is the type field.",
		Description: "The ``type`` of a client request is not known to the server.",
	},
	{
		Reason: UnknownInstructionId, Area: AreaRequest, Status: codes.NotFound,
		Message:     "The request refers to an action that is no longer open.",
		Hint:        "Reload the conversation and try again.",
		Check:       "Reply only to instructions that are still open; the instruction may already have been answered or expired.",
		Description: "A reply references an ``instruction_id`` for which no request (approval, tool validation, chat interface) is open.",
	},
	{
		Reason: OperationNotAllowed, Area: AreaRequest, Status: codes.FailedPrecondition,
		Message:     "This action is not possible at the moment.",
		Hint:        "",
		Check:       "The message names the rule; check the state of the workflow run.",
		Description: "The request is valid but not allowed for this workflow or in the current state, for example code execution on a chat interface that does not allow it, or an invalid approval option.",
	},

	// Auth
	{
		Reason: ApiKeyInvalid, Area: AreaAuth, Status: codes.Unauthenticated,
		Message:     "The API key is missing or invalid.",
		Hint:        "Check the API key configured in the client application.",
		Check:       "Compare the API key of the client with WORKFLOW_API_KEY (or EXEC_AGENT_API_KEY) of the server.",
		Description: "The API key sent by the client is missing or does not match the configured key.",
	},
	{
		Reason: TokenMissing, Area: AreaAuth, Status: codes.Unauthenticated,
		Message:     "You are not signed in.",
		Hint:        "Sign in and try again.",
		Check:       "The workflow has an auth_type, but the client sent no token.",
		Description: "The workflow requires token authentication but no token was sent.",
	},
	{
		Reason: TokenInvalid, Area: AreaAuth, Status: codes.Unauthenticated,
		Message:     "Your sign-in could not be verified.",
		Hint:        "Sign in again.",
		Check:       "Check the token issuer, audience and signature against the configured identity provider; details are in the server logs.",
		Description: "The access token could not be verified (bad signature, wrong issuer or audience, malformed).",
	},
	{
		Reason: TokenExpired, Area: AreaAuth, Status: codes.Unauthenticated,
		Message:     "Your sign-in has expired.",
		Hint:        "Sign in again.",
		Check:       "The client sent an expired token; check that it refreshes tokens.",
		Description: "The access token is expired.",
	},
	{
		Reason: AccessDenied, Area: AreaAuth, Status: codes.PermissionDenied,
		Message:     "You do not have access to this application.",
		Hint:        "Ask your administrator for access.",
		Check:       "The user is authenticated but not authorized for the workflow (metadata.workflow_id).",
		Description: "The caller is authenticated but not allowed to use the requested workflow.",
	},
	{
		Reason: AuthProviderUnavailable, Area: AreaAuth, Status: codes.Unavailable, Retryable: true,
		Message:     "Your sign-in could not be checked right now.",
		Hint:        "Try again in a moment.",
		Check:       "Check the network connection from the server to the identity provider (JWKS or OpenID endpoint).",
		Description: "The token could not be verified because the identity provider (for example the JWKS endpoint) is unreachable.",
	},
	{
		Reason: AuthMisconfigured, Area: AreaAuth, Status: codes.Internal,
		Message:     "Sign-in is not set up correctly on the server.",
		Hint:        "Contact your administrator.",
		Check:       "Check the authentication settings of the server; the missing or invalid setting is named in the server logs under the error_id.",
		Description: "The server's authentication configuration is incomplete or invalid. Details are only in the server logs.",
	},

	// Workflows and sessions
	{
		Reason: WorkflowNotFound, Area: AreaWorkflow, Status: codes.NotFound,
		Message:     "The requested application is not available.",
		Hint:        "Check the address or the configuration of the client application.",
		Check:       "No workflow with the ID in metadata.workflow_id is deployed; list the available workflows.",
		Description: "No workflow with the given ID is deployed on the server.",
	},
	{
		Reason: WorkflowRunNotFound, Area: AreaWorkflow, Status: codes.NotFound,
		Message:     "The conversation was not found.",
		Hint:        "Start a new conversation.",
		Check:       "No stored workflow run with the given ID exists in the conversation storage.",
		Description: "No stored workflow run with the given ID exists.",
	},
	{
		Reason: SnapshotNotFound, Area: AreaWorkflow, Status: codes.NotFound,
		Message:     "This point of the conversation could not be restored.",
		Hint:        "Start a new conversation.",
		Check:       "No snapshot with the given ID exists for the workflow run.",
		Description: "No snapshot with the given ID exists for this workflow run.",
	},
	{
		Reason: ConversationNotSaved, Area: AreaWorkflow, Status: codes.Unavailable,
		Message:     "The conversation could not be saved.",
		Hint:        "You can continue, but this point of the conversation cannot be restored later.",
		Check:       "Taking or storing a snapshot failed; the run continues. Check the conversation storage (metadata.dependency) and the server logs under the error_id.",
		Description: "A snapshot of the conversation could not be taken or stored. The workflow run continues.",
	},
	{
		Reason: SessionNotFound, Area: AreaWorkflow, Status: codes.NotFound,
		Message:     "The session has ended.",
		Hint:        "Start a new session.",
		Check:       "The session ended or timed out after inactivity (MCP_SESSION_IDLE_TIMEOUT_MINUTES).",
		Description: "No active session with the given ID exists (MCP).",
	},
	{
		Reason: WorkflowRunEnded, Area: AreaWorkflow, Status: codes.FailedPrecondition,
		Message:     "The conversation has ended.",
		Hint:        "Start a new conversation.",
		Check:       "The request was sent after the workflow run ended.",
		Description: "The request was sent to a workflow run that has already ended.",
	},
	{
		Reason: SessionBusy, Area: AreaWorkflow, Status: codes.Aborted, Retryable: true,
		Message:     "Your previous request is still being processed.",
		Hint:        "Wait for it to finish, then try again.",
		Check:       "A concurrent request is running for the same session.",
		Description: "A concurrent request is already running for the same session.",
	},
	{
		Reason: SessionLimitReached, Area: AreaWorkflow, Status: codes.ResourceExhausted, Retryable: true,
		Message:     "Too many sessions are open.",
		Hint:        "Close unused sessions or try again later.",
		Check:       "The server's session limit (MCP_MAX_CONCURRENT_SESSIONS) is reached.",
		Description: "The server's limit of concurrent sessions is reached.",
	},
	{
		Reason: WorkflowLocked, Area: AreaWorkflow, Status: codes.FailedPrecondition,
		Message:     "The workflow is locked and cannot be changed.",
		Hint:        "",
		Check:       "The workflow is marked as locked.",
		Description: "A modification was requested for a locked workflow.",
	},
	{
		Reason: WorkflowAlreadyExists, Area: AreaWorkflow, Status: codes.AlreadyExists,
		Message:     "A workflow with this name already exists.",
		Hint:        "Choose a different name.",
		Check:       "A workflow file with the same name exists in the workflow store.",
		Description: "A workflow or workflow file with the same name already exists.",
	},
	{
		Reason: ResourceNotFound, Area: AreaWorkflow, Status: codes.NotFound,
		Message:     "The requested item does not exist.",
		Hint:        "",
		Check:       "metadata.resource names the kind of item that was not found.",
		Description: "A referenced resource (for example a function, binary or playground) does not exist. ``metadata.resource`` names the kind of resource.",
	},

	// Workflow definition (product faults)
	{
		Reason: WorkflowDefinitionInvalid, Area: AreaDefinition, Status: codes.FailedPrecondition, ProductFault: true,
		Message:     workflowFaultMessage,
		Hint:        productFaultHint,
		Check:       "Check the workflow definition at the node in metadata.node_id; metadata.detail and the server logs describe the problem.",
		Description: "The workflow definition is inconsistent, for example an unknown node type or broken node connections.",
	},
	{
		Reason: FunctionNotFound, Area: AreaDefinition, Status: codes.FailedPrecondition, ProductFault: true,
		Message:     workflowFaultMessage,
		Hint:        productFaultHint,
		Check:       "Check that the function in metadata.function exists in the deployed function version.",
		Description: "A workflow node references a function that is not available on the server.",
	},
	{
		Reason: BinaryNotFound, Area: AreaDefinition, Status: codes.FailedPrecondition, ProductFault: true,
		Message:     workflowFaultMessage,
		Hint:        productFaultHint,
		Check:       "Check that the binary in metadata.binary is uploaded.",
		Description: "A workflow node references a binary that is not available on the server.",
	},
	{
		Reason: TypeMismatch, Area: AreaDefinition, Status: codes.FailedPrecondition, ProductFault: true,
		Message:     workflowFaultMessage,
		Hint:        productFaultHint,
		Check:       "Check the input or variable in metadata.field at the node in metadata.node_id against the type its source produces.",
		Description: "A value passed between workflow nodes does not have the type the receiving node expects.",
	},

	// Features and server configuration
	{
		Reason: FeatureDisabled, Area: AreaConfig, Status: codes.FailedPrecondition,
		Message:     "This feature is not available.",
		Hint:        "Contact your administrator to enable it.",
		Check:       "Enable the feature in metadata.feature; metadata.config_key names the setting.",
		Description: "The request needs a feature that is disabled in the server configuration, for example conversation history without a configured conversation storage.",
	},
	{
		Reason: ServerMisconfigured, Area: AreaConfig, Status: codes.FailedPrecondition,
		Message:     "The server is not set up correctly for this request.",
		Hint:        "Contact your administrator.",
		Check:       "Check the setting in metadata.config_key, or the credentials the server uses for the service in metadata.dependency.",
		Description: "A server setting needed for this request is missing or invalid, or internal services reject the server's credentials.",
	},

	// Dependencies
	{
		Reason: DependencyUnavailable, Area: AreaDependency, Status: codes.Unavailable, Retryable: true,
		Message:     "A required service is currently unavailable.",
		Hint:        "Try again in a moment.",
		Check:       "Check that the service in metadata.dependency is running and reachable from the server.",
		Description: "A backend service needed for the request cannot be reached. ``metadata.dependency`` names the kind of service.",
	},
	{
		Reason: DependencyTimeout, Area: AreaDependency, Status: codes.DeadlineExceeded, Retryable: true,
		Message:     "A required service did not respond in time.",
		Hint:        "Try again in a moment.",
		Check:       "Check the load of the service in metadata.dependency.",
		Description: "A backend service needed for the request timed out.",
	},
	{
		Reason: DependencyError, Area: AreaDependency, Status: codes.Internal, ProductFault: true,
		Message:     internalFaultMessage,
		Hint:        productFaultHint,
		Check:       "The service in metadata.dependency returned an unexpected error; see the server logs under the error_id.",
		Description: "A backend service needed for the request returned an unexpected error.",
	},

	// LLM provider
	{
		Reason: LlmProviderAuthFailed, Area: AreaLlm, Status: codes.FailedPrecondition,
		Message:     "The language model provider rejected the API key.",
		Hint:        "Check the API key and permissions configured for the model.",
		Check:       "The provider in metadata.provider returned 401 or 403 for the model in metadata.model.",
		Description: "The LLM provider returned 401 or 403. The API key is invalid, expired or lacks permission.",
	},
	{
		Reason: LlmModelNotFound, Area: AreaLlm, Status: codes.FailedPrecondition,
		Message:     "The configured language model was not found.",
		Hint:        "Check the model name, deployment name and endpoint of the configured model.",
		Check:       "The provider in metadata.provider returned 404 for the model in metadata.model.",
		Description: "The LLM provider returned 404 for the configured model or deployment.",
	},
	{
		Reason: LlmRateLimited, Area: AreaLlm, Status: codes.ResourceExhausted, Retryable: true,
		Message:     "The language model is receiving too many requests.",
		Hint:        "Try again in a moment, or raise the rate limit of the model deployment.",
		Check:       "The provider returned 429; metadata.retry_after_seconds is set when the provider tells how long to wait.",
		Description: "The LLM provider returned 429 because of a rate limit. ``metadata.retry_after_seconds`` is set when the provider tells how long to wait.",
	},
	{
		Reason: LlmQuotaExceeded, Area: AreaLlm, Status: codes.ResourceExhausted,
		Message:     "The language model quota is used up.",
		Hint:        "Check the billing and quota of the model provider account.",
		Check:       "The quota or billing limit of the account behind the model in metadata.model is exhausted.",
		Description: "The quota or billing limit of the LLM provider account is exhausted.",
	},
	{
		Reason: LlmContextLengthExceeded, Area: AreaLlm, Status: codes.InvalidArgument,
		Message:     "The conversation is too long for the language model.",
		Hint:        "Start a new conversation or shorten your input.",
		Check:       "The prompt including the history exceeds the context length of the model in metadata.model.",
		Description: "The prompt, including the conversation history, exceeds the model's context length.",
	},
	{
		Reason: LlmContentFiltered, Area: AreaLlm, Status: codes.InvalidArgument,
		Message:     "The request was blocked by the language model's content filter.",
		Hint:        "Rephrase your request.",
		Check:       "The content or safety filter of the provider in metadata.provider blocked the prompt or the response.",
		Description: "The provider's content or safety filter blocked the prompt or the response.",
	},
	{
		Reason: LlmRequestRejected, Area: AreaLlm, Status: codes.InvalidArgument,
		Message:     "The language model rejected the request.",
		Hint:        "Check the options configured for the model.",
		Check:       "The provider returned 400, 413 or 422; the message contains the provider's reason.",
		Description: "The LLM provider rejected the request as invalid (400, 413 or 422).",
	},
	{
		Reason: LlmTimeout, Area: AreaLlm, Status: codes.DeadlineExceeded, Retryable: true,
		Message:     "The language model did not respond in time.",
		Hint:        "Try again in a moment.",
		Check:       "The request to the provider in metadata.provider timed out.",
		Description: "The request to the LLM provider timed out.",
	},
	{
		Reason: LlmProviderUnavailable, Area: AreaLlm, Status: codes.Unavailable, Retryable: true,
		Message:     "The language model is currently unavailable.",
		Hint:        "Try again in a moment. If the problem persists, check the model endpoint and the network access to the provider.",
		Check:       "The provider in metadata.provider is unreachable, returned a 5xx error, or the TLS connection failed.",
		Description: "The LLM provider is unreachable or returned a server error (5xx), or the TLS connection failed.",
	},

	// Execution
	{
		Reason: FunctionExecutionFailed, Area: AreaExecution, Status: codes.Internal, ProductFault: true,
		Message:     workflowFaultMessage,
		Hint:        productFaultHint,
		Check:       "The function in metadata.function failed at the node in metadata.node_id; metadata.detail and the server logs describe the failure.",
		Description: "A function executed by a workflow node failed.",
	},
	{
		Reason: CodeExecutionFailed, Area: AreaExecution, Status: codes.FailedPrecondition,
		Message:     "The code could not be executed.",
		Hint:        "Check the code and its output.",
		Check:       "Code sent for execution could not be run or failed; see the execution output.",
		Description: "Code sent for execution could not be run or failed.",
	},
	{
		Reason: ToolCallFailed, Area: AreaExecution, Status: codes.FailedPrecondition, ProductFault: true,
		Message:     workflowFaultMessage,
		Hint:        productFaultHint,
		Check:       "The LLM selected a tool the node does not provide (metadata.tool), or more tool calls than allowed.",
		Description: "A tool call selected by the LLM could not be carried out.",
	},
	{
		Reason: WorkflowTimeout, Area: AreaExecution, Status: codes.DeadlineExceeded, Retryable: true,
		Message:     "The response took too long.",
		Hint:        "Try again.",
		Check:       "The workflow did not respond within the timeout in metadata.config_key.",
		Description: "The workflow did not produce a response within the configured timeout.",
	},
	{
		Reason: Cancelled, Area: AreaExecution, Status: codes.Canceled,
		Message:     "The request was cancelled.",
		Hint:        "",
		Check:       "The client disconnected or cancelled the request.",
		Description: "The request or workflow run was cancelled, usually because the client disconnected.",
	},

	// Internal
	{
		Reason: InternalError, Area: AreaInternal, Status: codes.Internal, ProductFault: true,
		Message:     internalFaultMessage,
		Hint:        productFaultHint,
		Check:       "Look up the error_id in the server logs; they contain the full cause.",
		Description: "An unexpected server error. Details are only in the server logs, under the ``error_id``.",
	},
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
