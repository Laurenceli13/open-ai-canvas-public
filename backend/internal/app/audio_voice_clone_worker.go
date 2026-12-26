package app

import (
	"context"
	"log/slog"
	"time"
)

const (
	audioVoiceCloneWorkerInterval = 10 * time.Second
	audioVoiceCloneWorkerBatch    = 10
)

func (s *Service) startAudioVoiceCloneWorker() {
	s.runWorkerLoop(func(ctx context.Context) {
		ticker := time.NewTicker(audioVoiceCloneWorkerInterval)
		defer ticker.Stop()
		for {
			s.reconcileAudioVoiceClones(ctx)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	})
}

func (s *Service) reconcileAudioVoiceClones(ctx context.Context) {
	tasks, err := s.repo.WithContext(ctx).ProcessingAudioVoiceCloneTasks(audioVoiceCloneWorkerBatch)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("声音复刻任务扫描失败", "error", err)
		}
		return
	}
	for index := range tasks {
		if ctx.Err() != nil {
			return
		}
		task := &tasks[index]
		attemptCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		_, err := s.refreshAudioVoiceCloneTask(attemptCtx, task)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("声音复刻任务状态查询失败", "taskId", task.ID, "provider", task.Provider, "error", err)
		}
	}
}
