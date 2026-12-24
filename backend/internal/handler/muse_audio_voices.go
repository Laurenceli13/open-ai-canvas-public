package handler

import (
	"strings"
	"time"

	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterMuseAudioVoiceRoutes(r *gin.RouterGroup, svc *service.Service) {
	r.GET("/audio/muse-voices", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		if !enforceRateLimit(c, "muse-audio-voices:"+user.ID, 60, time.Minute) {
			return
		}
		modelKey := strings.TrimSpace(c.Query("modelKey"))
		if modelKey == "" {
			modelKey = strings.TrimSpace(c.Query("model"))
		}
		catalog, err := svc.MuseAudioVoiceCatalog(
			c.Request.Context(),
			user,
			c.Query("channelId"),
			modelKey,
			c.Query("logicalModelId"),
		)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, catalog)
	})
}
