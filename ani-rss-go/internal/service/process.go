// Package service — 服务启停
package service

import (
	"log/slog"
	"os"
	"time"
)

// RestartService 以退出码 0 退出，由守护进程接管重启
func RestartService() {
	slog.Info("正在重启")
	exitLater(0)
}

// ShutdownService 以退出码 1 关闭服务
func ShutdownService() {
	slog.Info("正在关闭")
	exitLater(1)
}

// exitLater 延迟 3 秒退出，让接口有时间返回响应
func exitLater(code int) {
	go func() {
		time.Sleep(3 * time.Second)
		os.Exit(code)
	}()
}
