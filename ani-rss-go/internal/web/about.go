package web

import (
	"github.com/gin-gonic/gin"

	"ani-rss-go/internal/service"
)

// handleAbout 查看关于信息
func handleAbout(c *gin.Context) {
	ok(c, service.About())
}

func handleRuntimeInfo(c *gin.Context) {
	ok(c, service.GetRuntimeInfo())
}

func handleRestartService(c *gin.Context) {
	service.RestartService()
	okMsg(c, nil, "正在重启")
}

func handleStopService(c *gin.Context) {
	service.ShutdownService()
	okMsg(c, nil, "正在关闭")
}
