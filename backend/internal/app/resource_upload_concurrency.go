package app

import (
	"context"
	"strings"
	"time"
)

const resourceUploadSlotTTL = 30 * time.Minute

// acquireResourceUploadSlot applies the administrator's global and per-user
// limits through the same lease coordinator used by channel dispatch. The
// lease is released before the HTTP handler returns; a crashed worker can
// therefore only hold a slot until its TTL expires.
func (s *Service) acquireResourceUploadSlot(ctx context.Context, userID string) (func(), error) {
	if s == nil || s.coordinator == nil {
		return func() {}, nil
	}
	policy, err := s.RuntimePolicy()
	if err != nil {
		return nil, err
	}
	if policy.Storage.UploadConcurrency <= 0 || policy.Storage.PerUserUploadConcurrency <= 0 {
		return func() {}, nil
	}
	waitCtx, cancel := context.WithTimeout(ctx, resourceUploadSlotTTL)
	defer cancel()
	globalRelease, err := s.coordinator.AcquireWithWait(waitCtx, "resource-upload:global", policy.Storage.UploadConcurrency, resourceUploadSlotTTL)
	if err != nil {
		return nil, NewAppError(429, "上传任务繁忙，请稍后重试")
	}
	userRelease, err := s.coordinator.AcquireWithWait(waitCtx, "resource-upload:user:"+strings.TrimSpace(userID), policy.Storage.PerUserUploadConcurrency, resourceUploadSlotTTL)
	if err != nil {
		globalRelease()
		return nil, NewAppError(429, "当前账号上传并发已满，请稍后重试")
	}
	return func() {
		userRelease()
		globalRelease()
	}, nil
}
