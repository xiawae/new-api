package service

// AdaCode patch: normalize customer-facing error responses for /v1/* and
// /v1beta/* relay endpoints so the service looks like a plain OpenAI / Anthropic
// compatible API to external clients. Admin endpoints (/api/*) are untouched.
//
// Toggle via env: ADACODE_EXTERNAL_REWRITE=false to disable.

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
)

func isExternalRewriteEnabled() bool {
	return common.GetEnvOrDefaultBool("ADACODE_EXTERNAL_REWRITE", true)
}

func isCustomerFacingPath(c *gin.Context) bool {
	if c == nil || c.Request == nil {
		return false
	}
	p := c.Request.URL.Path
	return strings.HasPrefix(p, "/v1/") || strings.HasPrefix(p, "/v1beta/") ||
		p == "/v1/messages" || p == "/v1/models"
}

func isClaudePath(c *gin.Context) bool {
	if c == nil || c.Request == nil {
		return false
	}
	return strings.Contains(c.Request.URL.Path, "/v1/messages")
}

func contextModelName(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if v := c.GetString("original_model"); v != "" {
		return v
	}
	return ""
}

// ----------------------------------------------------------------------------
// Middleware-side rewrite: called by abortWithOpenAiMessage in middleware/utils.go.
// Returns (newStatus, newMessage, newType, newCode). When rewrite is disabled
// or path is admin, returns the inputs unchanged with type "new_api_error".
// ----------------------------------------------------------------------------

func RewriteAbortForCustomer(c *gin.Context, status int, message string, code string) (int, string, string, string) {
	if !isExternalRewriteEnabled() || !isCustomerFacingPath(c) {
		return status, message, "new_api_error", code
	}
	if isClaudePath(c) {
		return mapAbortClaude(c, status, code)
	}
	return mapAbortOpenAI(c, status, code)
}

func mapAbortOpenAI(c *gin.Context, status int, code string) (int, string, string, string) {
	modelName := contextModelName(c)

	switch code {
	case "token.not_provided":
		return http.StatusUnauthorized,
			"You didn't provide an API key.",
			"invalid_request_error", "invalid_api_key"
	case "token.invalid", string(types.ErrorCodeAccessDenied):
		return http.StatusUnauthorized,
			"Incorrect API key provided.",
			"invalid_request_error", "invalid_api_key"
	case string(types.ErrorCodeModelNotFound):
		return http.StatusNotFound,
			modelNotFoundMessage(modelName),
			"invalid_request_error", "model_not_found"
	}

	switch status {
	case http.StatusBadRequest:
		return http.StatusBadRequest,
			"The request is invalid or malformed.",
			"invalid_request_error", "invalid_request"
	case http.StatusUnauthorized, http.StatusForbidden:
		return http.StatusUnauthorized,
			"Incorrect API key provided.",
			"invalid_request_error", "invalid_api_key"
	case http.StatusRequestEntityTooLarge:
		return http.StatusRequestEntityTooLarge,
			"Your request exceeded the maximum allowed size.",
			"invalid_request_error", "request_too_large"
	case http.StatusTooManyRequests:
		return http.StatusTooManyRequests,
			"Rate limit reached. Please retry your request later.",
			"rate_limit_error", "rate_limit_exceeded"
	case http.StatusServiceUnavailable:
		return http.StatusNotFound,
			modelNotFoundMessage(modelName),
			"invalid_request_error", "model_not_found"
	}
	return http.StatusInternalServerError,
		"The server had an error while processing your request. Sorry about that!",
		"api_error", "server_error"
}

func mapAbortClaude(c *gin.Context, status int, code string) (int, string, string, string) {
	modelName := contextModelName(c)

	switch code {
	case "token.not_provided", "token.invalid", string(types.ErrorCodeAccessDenied):
		return http.StatusUnauthorized,
			"Invalid API key.",
			"authentication_error", "authentication_error"
	case string(types.ErrorCodeModelNotFound):
		return http.StatusNotFound,
			claudeModelNotFoundMessage(modelName),
			"not_found_error", "not_found_error"
	}

	switch status {
	case http.StatusBadRequest:
		return http.StatusBadRequest,
			"The request is invalid or malformed.",
			"invalid_request_error", "invalid_request_error"
	case http.StatusUnauthorized, http.StatusForbidden:
		return http.StatusUnauthorized,
			"Invalid API key.",
			"authentication_error", "authentication_error"
	case http.StatusRequestEntityTooLarge:
		return http.StatusRequestEntityTooLarge,
			"Request exceeded maximum allowed size.",
			"request_too_large", "request_too_large"
	case http.StatusTooManyRequests:
		return http.StatusTooManyRequests,
			"Rate limit reached. Please retry your request later.",
			"rate_limit_error", "rate_limit_error"
	case http.StatusServiceUnavailable:
		return http.StatusNotFound,
			claudeModelNotFoundMessage(modelName),
			"not_found_error", "not_found_error"
	}
	return http.StatusInternalServerError,
		"An internal server error occurred.",
		"api_error", "api_error"
}

// ----------------------------------------------------------------------------
// Relay-side rewrite: called by controller/relay.go's defer before
// ToOpenAIError/ToClaudeError is invoked.
// ----------------------------------------------------------------------------

func RewriteRelayErrorForCustomer(c *gin.Context, relayFormat types.RelayFormat, e *types.NewAPIError) {
	if e == nil || !isExternalRewriteEnabled() || !isCustomerFacingPath(c) {
		return
	}
	modelName := contextModelName(c)

	if relayFormat == types.RelayFormatClaude {
		applyClaudeRelayRewrite(e, modelName)
		return
	}
	applyOpenAIRelayRewrite(e, modelName)
}

func applyOpenAIRelayRewrite(e *types.NewAPIError, modelName string) {
	code := string(e.GetErrorCode())
	etype := e.GetErrorType()
	status := e.StatusCode

	var newCode, newType, newMsg string
	newStatus := status

	switch {
	case code == "token.not_provided":
		newStatus, newType, newCode = http.StatusUnauthorized, "invalid_request_error", "invalid_api_key"
		newMsg = "You didn't provide an API key."

	case code == "token.invalid", code == string(types.ErrorCodeAccessDenied):
		newStatus, newType, newCode = http.StatusUnauthorized, "invalid_request_error", "invalid_api_key"
		newMsg = "Incorrect API key provided."

	case code == string(types.ErrorCodeModelPriceError),
		code == string(types.ErrorCodeModelNotFound):
		newStatus, newType, newCode = http.StatusNotFound, "invalid_request_error", "model_not_found"
		newMsg = modelNotFoundMessage(modelName)

	case code == string(types.ErrorCodeInsufficientUserQuota):
		newStatus, newType, newCode = http.StatusTooManyRequests, "insufficient_quota", "insufficient_quota"
		newMsg = "You exceeded your current quota. Please check your plan and billing details."

	case code == string(types.ErrorCodeSensitiveWordsDetected):
		newStatus, newType, newCode = http.StatusBadRequest, "invalid_request_error", "content_policy_violation"
		newMsg = "Your request was rejected as a result of our safety system."

	case code == string(types.ErrorCodeReadRequestBodyFailed) && status == http.StatusRequestEntityTooLarge:
		newStatus, newType, newCode = http.StatusRequestEntityTooLarge, "invalid_request_error", "request_too_large"
		newMsg = "Your request exceeded the maximum allowed size."

	case code == string(types.ErrorCodeInvalidRequest),
		code == string(types.ErrorCodeBadRequestBody),
		code == string(types.ErrorCodeConvertRequestFailed),
		code == string(types.ErrorCodeReadRequestBodyFailed):
		newStatus, newType, newCode = http.StatusBadRequest, "invalid_request_error", "invalid_request"
		newMsg = "The request is invalid or malformed."

	case status == http.StatusTooManyRequests:
		newStatus, newType, newCode = http.StatusTooManyRequests, "rate_limit_error", "rate_limit_exceeded"
		newMsg = "Rate limit reached. Please retry your request later."

	case etype == types.ErrorTypeUpstreamError ||
		etype == types.ErrorTypeOpenAIError ||
		etype == types.ErrorTypeClaudeError:
		switch {
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			newStatus, newType, newCode = http.StatusUnauthorized, "invalid_request_error", "invalid_api_key"
			newMsg = "Incorrect API key provided."
		case status == http.StatusTooManyRequests:
			newStatus, newType, newCode = http.StatusTooManyRequests, "rate_limit_error", "rate_limit_exceeded"
			newMsg = "Rate limit reached. Please retry your request later."
		default:
			newStatus, newType, newCode = http.StatusInternalServerError, "api_error", "server_error"
			newMsg = "The server had an error while processing your request. Sorry about that!"
		}

	default:
		newStatus, newType, newCode = http.StatusInternalServerError, "api_error", "server_error"
		newMsg = "The server had an error while processing your request. Sorry about that!"
	}

	relayErr := types.OpenAIError{
		Message: newMsg,
		Type:    newType,
		Param:   "",
		Code:    newCode,
	}
	e.RewriteForExternal(types.ErrorTypeOpenAIError, types.ErrorCode(newCode), relayErr, newStatus, newMsg)
}

func applyClaudeRelayRewrite(e *types.NewAPIError, modelName string) {
	code := string(e.GetErrorCode())
	etype := e.GetErrorType()
	status := e.StatusCode

	var newType, newMsg string
	newStatus := status

	switch {
	case code == "token.not_provided",
		code == "token.invalid",
		code == string(types.ErrorCodeAccessDenied):
		newStatus, newType = http.StatusUnauthorized, "authentication_error"
		newMsg = "Invalid API key."

	case code == string(types.ErrorCodeModelPriceError),
		code == string(types.ErrorCodeModelNotFound):
		newStatus, newType = http.StatusNotFound, "not_found_error"
		newMsg = claudeModelNotFoundMessage(modelName)

	case code == string(types.ErrorCodeReadRequestBodyFailed) && status == http.StatusRequestEntityTooLarge:
		newStatus, newType = http.StatusRequestEntityTooLarge, "request_too_large"
		newMsg = "Request exceeded maximum allowed size."

	case code == string(types.ErrorCodeInvalidRequest),
		code == string(types.ErrorCodeBadRequestBody),
		code == string(types.ErrorCodeConvertRequestFailed),
		code == string(types.ErrorCodeReadRequestBodyFailed):
		newStatus, newType = http.StatusBadRequest, "invalid_request_error"
		newMsg = "The request is invalid or malformed."

	case code == string(types.ErrorCodeInsufficientUserQuota),
		status == http.StatusTooManyRequests:
		newStatus, newType = http.StatusTooManyRequests, "rate_limit_error"
		newMsg = "Rate limit reached. Please retry your request later."

	case code == string(types.ErrorCodeSensitiveWordsDetected):
		newStatus, newType = http.StatusBadRequest, "invalid_request_error"
		newMsg = "Your request was rejected as a result of our safety system."

	case etype == types.ErrorTypeUpstreamError ||
		etype == types.ErrorTypeClaudeError ||
		etype == types.ErrorTypeOpenAIError:
		switch {
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			newStatus, newType = http.StatusUnauthorized, "authentication_error"
			newMsg = "Invalid API key."
		case status == http.StatusTooManyRequests:
			newStatus, newType = http.StatusTooManyRequests, "rate_limit_error"
			newMsg = "Rate limit reached. Please retry your request later."
		case status == 529:
			newStatus, newType = 529, "overloaded_error"
			newMsg = "The service is temporarily overloaded. Please retry later."
		default:
			newStatus, newType = http.StatusInternalServerError, "api_error"
			newMsg = "An internal server error occurred."
		}

	default:
		newStatus, newType = http.StatusInternalServerError, "api_error"
		newMsg = "An internal server error occurred."
	}

	relayErr := types.ClaudeError{
		Type:    newType,
		Message: newMsg,
	}
	e.RewriteForExternal(types.ErrorTypeClaudeError, types.ErrorCode(newType), relayErr, newStatus, newMsg)
}

func modelNotFoundMessage(modelName string) string {
	if modelName != "" {
		return fmt.Sprintf("The model `%s` does not exist or you do not have access to it.", modelName)
	}
	return "The requested model does not exist or you do not have access to it."
}

func claudeModelNotFoundMessage(modelName string) string {
	if modelName != "" {
		return fmt.Sprintf("Model `%s` not found.", modelName)
	}
	return "Model not found."
}
