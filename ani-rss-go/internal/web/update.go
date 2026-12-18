package web

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"ani-rss-go/internal/service"
)

func handleCheckUpdate(c *gin.Context) {
	info, err := service.CheckUpdate()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, info)
}

// handleUpdate 更新程序，替换完成后自动重启
func handleUpdate(c *gin.Context) {
	// 前端根据消息前缀「更新失败」判断是否等待重启
	result, err := service.StartUpdate()
	if err != nil {
		slog.Error("更新失败", "error", err)
		okMsg(c, nil, "更新失败，"+err.Error())
		return
	}
	switch result {
	case service.UpdateStarted:
		okMsg(c, nil, "更新成功, 正在重启...")
	case service.UpdateInProgress:
		okMsg(c, nil, "更新失败，已有更新任务正在进行")
	case service.UpdateUnavailable:
		okMsg(c, nil, "更新失败，当前没有可用更新")
	}
}
