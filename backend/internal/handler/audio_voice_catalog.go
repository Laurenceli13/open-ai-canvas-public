package handler

import (
	"net/http"
	"strings"
	"time"

	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterAudioVoiceCatalogRoutes(r *gin.RouterGroup, svc *service.Service) {
	r.GET("/audio/official-voices", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		if !enforceRateLimit(c, "official-audio-voices:"+user.ID, 120, time.Minute) {
			return
		}
		modelKey := strings.TrimSpace(c.Query("modelKey"))
		if modelKey == "" {
			modelKey = strings.TrimSpace(c.Query("model"))
		}
		catalog, err := svc.OfficialAudioVoiceCatalog(c.Query("provider"), modelKey)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, catalog)
	})

	r.GET("/admin/audio-voice-catalogs", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		items, err := svc.AdminAudioVoiceCatalogs(user)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"providers": items})
	})

	r.POST("/admin/audio-voice-catalogs/:provider/sync", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		result, err := svc.SyncAudioVoiceCatalog(user, c.Param("provider"))
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})

	r.GET("/admin/audio-voice-clone-settings", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		result, err := svc.AdminAudioVoiceClonePolicy(user)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})

	r.PUT("/admin/audio-voice-clone-settings", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		var request service.AudioVoiceClonePolicy
		if err := c.ShouldBindJSON(&request); err != nil {
			fail(c, http.StatusBadRequest, err)
			return
		}
		result, err := svc.UpdateAudioVoiceClonePolicy(user, request)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})

	r.GET("/audio/voice-clones/config", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		result, err := svc.AudioVoiceCloneConfig(
			user, c.Query("provider"), c.Query("channelId"), c.Query("modelKey"), c.Query("logicalModelId"),
		)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})
}
