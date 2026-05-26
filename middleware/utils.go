package middleware

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

func abortWithOpenAiMessage(c *gin.Context, statusCode int, message string, code ...types.ErrorCode) {
	codeStr := ""
	if len(code) > 0 {
		codeStr = string(code[0])
	}
	userId := c.GetInt("id")

	// AdaCode patch: normalize customer-facing error responses for /v1/* endpoints.
	// Keeps original Chinese messages for admin / debugging paths.
	newStatus, newMessage, newType, newCode := service.RewriteAbortForCustomer(c, statusCode, message, codeStr)

	// For Claude API path, emit Anthropic-compatible structure: {"type":"error","error":{...}}
	if strings.Contains(c.Request.URL.Path, "/v1/messages") && newType != "new_api_error" {
		c.JSON(newStatus, gin.H{
			"type": "error",
			"error": gin.H{
				"type":    newType,
				"message": common.MessageWithRequestId(newMessage, c.GetString(common.RequestIdKey)),
			},
		})
	} else {
		c.JSON(newStatus, gin.H{
			"error": gin.H{
				"message": common.MessageWithRequestId(newMessage, c.GetString(common.RequestIdKey)),
				"type":    newType,
				"code":    newCode,
			},
		})
	}
	c.Abort()
	logger.LogError(c.Request.Context(), fmt.Sprintf("user %d | %s", userId, message))
}

func abortWithMidjourneyMessage(c *gin.Context, statusCode int, code int, description string) {
	c.JSON(statusCode, gin.H{
		"description": description,
		"type":        "new_api_error",
		"code":        code,
	})
	c.Abort()
	logger.LogError(c.Request.Context(), description)
}
