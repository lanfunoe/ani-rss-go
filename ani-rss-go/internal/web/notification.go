package web

import (
	"errors"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"

	"ani-rss-go/internal/config"
	"ani-rss-go/internal/emby"
	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/notification"
	"ani-rss-go/internal/service"
)

// handleNotificationTest 测试通知
func handleNotificationTest(c *gin.Context) {
	in, okBind := bind[entity.NotificationConfig](c)
	if !okBind {
		return
	}
	// 旧配置可能包含已移除的通知类型
	if !notification.Supported(in.NotificationType) {
		fail(c, errors.New("该通知类型已不受支持"))
		return
	}
	done := make(chan bool, 1)
	go func() {
		success := false
		// 发生 panic 时也返回结果，避免等待超时
		defer func() {
			if r := recover(); r != nil {
				slog.Error("测试通知异常", "type", in.NotificationType, "error", r, "stack", string(debug.Stack()))
			}
			done <- success
		}()
		success = service.NotificationTest(in)
	}()
	select {
	case r := <-done:
		if !r {
			fail(c, errors.New("测试通知失败"))
			return
		}
		ok(c, true)
	case <-time.After(30 * time.Second):
		fail(c, errors.New("测试超时"))
	}
}

// handleNewNotification 新的通知
func handleNewNotification(c *gin.Context) {
	ok(c, config.NewNotification())
}

// handleGetTgUpdates 获取TG最近消息
func handleGetTgUpdates(c *gin.Context) {
	in, okBind := bind[entity.NotificationConfig](c)
	if !okBind {
		return
	}
	updates, err := notification.TgUpdates(in)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, updates)
}

// handleGetEmbyViews 获取Emby媒体库列表
func handleGetEmbyViews(c *gin.Context) {
	in, okBind := bind[entity.NotificationConfig](c)
	if !okBind {
		return
	}
	views, err := emby.Views(in.EmbyHost, in.EmbyApiKey)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, views)
}
