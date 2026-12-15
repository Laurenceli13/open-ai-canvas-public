package handler

import (
	"net/http"

	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterAdminBackupRoutes(r *gin.RouterGroup, svc *service.Service) {
	r.GET("/admin/backup/settings", func(c *gin.Context) {
		actor, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		setting, err := svc.AdminBackupSettings(actor)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"setting": setting})
	})
	r.PATCH("/admin/backup/settings", func(c *gin.Context) {
		actor, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
		var request service.BackupSettingsRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			fail(c, http.StatusBadRequest, err)
			return
		}
		setting, err := svc.UpdateBackupSettings(actor, request)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"setting": setting})
	})
	r.POST("/admin/backup/test", func(c *gin.Context) {
		actor, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		message, err := svc.TestBackupDestination(actor)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"message": message})
	})
	r.POST("/admin/backup/run", func(c *gin.Context) {
		actor, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		run, err := svc.StartBackupRun(actor, "manual")
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"run": run})
	})
	r.GET("/admin/backup/runs", func(c *gin.Context) {
		actor, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		runs, err := svc.AdminBackupRuns(actor, 50)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"runs": runs})
	})
	r.GET("/admin/backup/status", func(c *gin.Context) {
		actor, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		status, err := svc.AdminBackupStatus(actor)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, status)
	})
	r.GET("/admin/backup/runs/:id/download", func(c *gin.Context) {
		actor, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		download, err := svc.AdminBackupDownload(actor, c.Param("id"))
		if err != nil {
			failService(c, err)
			return
		}
		defer download.Stream.Close()
		c.DataFromReader(http.StatusOK, download.ContentLength, "application/gzip", download.Stream, map[string]string{
			"Content-Disposition": `attachment; filename="` + download.Filename + `"`,
			"Cache-Control":       "private, no-store",
		})
	})
}
