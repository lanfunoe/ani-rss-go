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
	if err := service.StartUpdate(); err != nil {
		slog.Error("更新失败", "error", err)
		okMsg(c, nil, "更新失败，"+err.Error())
		return
	}
	okMsg(c, nil, "更新成功, 正在重启...")
}
