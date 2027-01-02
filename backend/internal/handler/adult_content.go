package handler

import (
	"yingce/backend/internal/model"
	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterAdultContentRoutes 管理当前登录会话的成人内容确认状态。
func RegisterAdultContentRoutes(r *gin.RouterGroup, svc *service.Service) {
	r.GET("/adult-content", withUser(svc, func(c *gin.Context, _ *model.User) {
		status, err := svc.AdultContentStatus(sessionCookie(c))
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, status)
	}))
	r.POST("/adult-content/confirm", withUser(svc, func(c *gin.Context, _ *model.User) {
		status, err := svc.ConfirmAdultContent(sessionCookie(c))
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, status)
	}))
	r.DELETE("/adult-content", withUser(svc, func(c *gin.Context, _ *model.User) {
		status, err := svc.DisableAdultContent(sessionCookie(c))
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, status)
	}))
}

func adultContentAccess(c *gin.Context, svc *service.Service) bool {
	enabled, err := svc.AdultContentEnabled(sessionCookie(c))
	return err == nil && enabled
}
