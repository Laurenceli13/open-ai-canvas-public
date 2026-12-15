package handler

import (
	"net/http"
	"strings"
	"time"

	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterCanvasAgentBridgeRoutes(api *gin.RouterGroup, svc *service.Service) {
	api.GET("/agent/canvas/tokens", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		tokens, err := svc.ListCanvasAgentTokens(user.ID)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"tokens": tokens, "limit": 10})
	})
	api.POST("/agent/canvas/token", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		_, available := loadRuntimePolicy(c, svc)
		if !available || !enforceRateLimit(c, "canvas-agent-token:"+user.ID, 5, time.Minute) {
			return
		}
		view, err := svc.IssueCanvasAgentToken(user.ID)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, view)
	})
	api.DELETE("/agent/canvas/token/:id", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		if err := svc.RevokeCanvasAgentToken(user.ID, c.Param("id")); err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"deleted": true})
	})
	api.POST("/agent/canvas/execute", func(c *gin.Context) {
		userID, err := canvasAgentBearerUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
		var req struct {
			Action string         `json:"action"`
			Args   map[string]any `json:"args"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			fail(c, http.StatusBadRequest, err)
			return
		}
		policy, available := loadRuntimePolicy(c, svc)
		if !available || !enforceRateLimit(c, "canvas-agent-execute:"+userID, max(10, policy.Request.TaskCreatePerMinute), time.Minute) {
			return
		}
		result, err := svc.ExecuteCanvasAgentAction(userID, strings.TrimSpace(req.Action), req.Args)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})
}

func canvasAgentBearerUser(c *gin.Context, svc *service.Service) (string, error) {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", service.Unauthorized("缺少 Canvas Agent 连接密钥")
	}
	return svc.AuthenticateCanvasAgentToken(strings.TrimSpace(header[len(prefix):]))
}
