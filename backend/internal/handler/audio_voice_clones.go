package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

const audioVoiceCloneRequestMaxBytes = 11 << 20

func RegisterAudioVoiceCloneRoutes(r *gin.RouterGroup, svc *service.Service) {
	r.POST("/audio/voice-clones", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		if !enforceRateLimit(c, "audio-voice-clone-create:"+user.ID, 3, time.Minute) {
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, audioVoiceCloneRequestMaxBytes)
		file, err := c.FormFile("file")
		if err != nil {
			fail(c, http.StatusBadRequest, errors.New("请先上传参考音频"))
			return
		}
		opened, err := file.Open()
		if err != nil {
			fail(c, http.StatusBadRequest, errors.New("无法读取参考音频"))
			return
		}
		data, readErr := io.ReadAll(opened)
		_ = opened.Close()
		if readErr != nil {
			fail(c, http.StatusBadRequest, errors.New("无法读取参考音频"))
			return
		}
		consent, err := strconv.ParseBool(strings.TrimSpace(c.PostForm("consent")))
		if err != nil {
			fail(c, http.StatusBadRequest, errors.New("请先确认已获得声音授权"))
			return
		}
		idempotencyKey := strings.TrimSpace(c.PostForm("idempotencyKey"))
		if idempotencyKey == "" {
			idempotencyKey = strings.TrimSpace(c.GetHeader("Idempotency-Key"))
		}
		result, err := svc.CreateAudioVoiceClone(c.Request.Context(), user, service.AudioVoiceCloneInput{
			IdempotencyKey: idempotencyKey,
			Provider:       c.PostForm("provider"),
			ChannelID:      c.PostForm("channelId"),
			ModelKey:       c.PostForm("modelKey"),
			LogicalModelID: c.PostForm("logicalModelId"),
			Name:           c.PostForm("name"),
			Language:       c.PostForm("language"),
			Gender:         c.PostForm("gender"),
			Engine:         c.PostForm("engine"),
			SampleRate:     c.PostForm("sampleRate"),
			DemoText:       c.PostForm("demoText"),
			PromptText:     c.PostForm("promptText"),
			Consent:        consent,
			FileName:       file.Filename,
			MIMEType:       file.Header.Get("Content-Type"),
			Data:           data,
		})
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})

	r.POST("/audio/voice-clones/status", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		if !enforceRateLimit(c, "audio-voice-clone-status:"+user.ID, 60, time.Minute) {
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
		var request struct {
			CloneTaskID     string `json:"cloneTaskId"`
			Provider        string `json:"provider"`
			ChannelID       string `json:"channelId"`
			ModelKey        string `json:"modelKey"`
			LogicalModelID  string `json:"logicalModelId"`
			TaskID          string `json:"taskId"`
			VoiceID         string `json:"voiceId"`
			SpeakerID       string `json:"speakerId"`
			CustomSpeakerID string `json:"customSpeakerId"`
		}
		if err := c.ShouldBindJSON(&request); err != nil {
			fail(c, http.StatusBadRequest, errors.New("声音复刻状态参数无效"))
			return
		}
		result, err := svc.AudioVoiceCloneStatus(c.Request.Context(), user, service.AudioVoiceCloneStatusInput{
			CloneTaskID:     request.CloneTaskID,
			Provider:        request.Provider,
			ChannelID:       request.ChannelID,
			ModelKey:        request.ModelKey,
			LogicalModelID:  request.LogicalModelID,
			TaskID:          request.TaskID,
			VoiceID:         request.VoiceID,
			SpeakerID:       request.SpeakerID,
			CustomSpeakerID: request.CustomSpeakerID,
		})
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})

	r.GET("/audio/voice-clones/tasks", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		tasks, err := svc.AudioVoiceCloneTasks(user.ID, 30)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, gin.H{"tasks": tasks})
	})

	r.GET("/audio/voice-clones/tasks/:id", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		task, err := svc.AudioVoiceCloneTask(user.ID, c.Param("id"))
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, task)
	})

	r.POST("/audio/voice-clones/tasks/:id/refresh", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		if !enforceRateLimit(c, "audio-voice-clone-refresh:"+user.ID, 120, time.Minute) {
			return
		}
		result, err := svc.AudioVoiceCloneStatus(c.Request.Context(), user, service.AudioVoiceCloneStatusInput{CloneTaskID: c.Param("id")})
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})
}
