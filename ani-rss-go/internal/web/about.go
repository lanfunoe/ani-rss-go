package web

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ani-rss-go/internal/buildinfo"
	"ani-rss-go/internal/service"
)

// handleStop 停止服务（0=重启 1=关闭）
func handleStop(c *gin.Context) {
	status, found := requiredParam(c, "status")
	if !found {
		return
	}
	var name string
	var code int
	switch strings.TrimSpace(status) {
	case "0":
		name, code = "重启", 0
	case "1":
		name, code = "关闭", 1
	default:
		fail(c, fmt.Errorf("参数 status 无效: %s", status))
		return
	}
	slog.Info(fmt.Sprintf("正在%s", name))
	go func() {
		time.Sleep(3 * time.Second)
		os.Exit(code)
	}()
	okMsg(c, nil, "正在"+name)
}

// handleAbout 查看关于信息
func handleAbout(c *gin.Context) {
	ok(c, service.GetAbout(buildinfo.Version))
}

func handleRuntimeInfo(c *gin.Context) {
	ok(c, service.GetRuntimeInfo())
}

// handleUpdate 更新程序，替换完成后自动重启
func handleUpdate(c *gin.Context) {
	about := service.GetAbout(buildinfo.Version)
	if err := service.Update(about); err != nil {
		slog.Error("更新失败", "latest", about.Latest, "error", err)
		fail(c, fmt.Errorf("更新失败 %s, %w", about.Latest, err))
		return
	}
	okMsg(c, nil, "更新成功, 正在重启...")
}
