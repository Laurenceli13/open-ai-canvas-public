package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"yingce/backend/internal/model"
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
		if user.Role != model.UserRoleAdmin {
			failService(c, service.Forbidden("声音复刻当前仅管理员可用"))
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
		result, err := svc.CreateAudioVoiceClone(c.Request.Context(), user, service.AudioVoiceCloneInput{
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
		if user.Role != model.UserRoleAdmin {
			failService(c, service.Forbidden("声音复刻当前仅管理员可用"))
			return
		}
		if !enforceRateLimit(c, "audio-voice-clone-status:"+user.ID, 60, time.Minute) {
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
		var request struct {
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
}
