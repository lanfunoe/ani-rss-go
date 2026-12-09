// Package service — 版本检测与程序更新
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/httpc"
	"ani-rss-go/internal/utils"
)

var (
	aboutMu sync.Mutex
	// updating 正在更新程序，替换完成后保持为 true 直到重启
	updating atomic.Bool
)

// 发布 Go 版本的 GitHub 仓库
const (
	githubOwner = "lanfunoe"
	githubRepo  = "ani-rss-go"
)

// GetAbout 检测 GitHub 最新发布版本，结果缓存一分钟
// 下载信息取与当前平台对应的发布产物 ani-rss-go-<GOOS>-<GOARCH>[v<GOARM>][.exe]
func GetAbout(version string) *entity.About {
	aboutMu.Lock()
	defer aboutMu.Unlock()
	const key = "github#releases-latest"
	if v, ok := utils.CacheGet[*entity.About](key); ok {
		return v
	}
	about := &entity.About{Version: version}
	defer utils.Cache.Set(key, about, time.Minute)

	filename := "ani-rss-go-" + runtime.GOOS + "-" + runtime.GOARCH
	if info, ok := debug.ReadBuildInfo(); ok && runtime.GOARCH == "arm" {
		for _, s := range info.Settings {
			if s.Key == "GOARM" {
				filename += "v" + s.Value
			}
		}
	}
	if runtime.GOOS == "windows" {
		filename += ".exe"
	}
	info, err := githubUpdateInfo(githubOwner, githubRepo, filename, version)
	if err != nil {
		slog.Error("检测更新失败 " + err.Error())
		return about
	}
	about.UpdateInfo = *info
	return about
}

// Update 下载 about 中的新版本替换当前程序，3 秒后以相同参数与环境变量原地重启
func Update(about *entity.About) error {
	if !about.Update {
		return errors.New("无可用更新")
	}
	if runtime.GOOS == "windows" {
		return errors.New("Windows 不支持自动更新，请手动下载新版本")
	}
	if !updating.CompareAndSwap(false, true) {
		return errors.New("正在更新，请稍候")
	}
	exe, err := installUpdate(about)
	if err != nil {
		updating.Store(false)
		return err
	}
	slog.Info("已更新到 v" + about.Latest + "，正在重启")
	go func() {
		time.Sleep(3 * time.Second)
		// 成功时不会返回
		err := syscall.Exec(exe, os.Args, os.Environ())
		slog.Error("重启失败，新版本将在下次启动时生效", "error", err)
		updating.Store(false)
	}()
	return nil
}

// installUpdate 下载并校验新版本后原子替换当前程序，返回程序路径
func installUpdate(about *entity.About) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", err
	}
	stat, err := os.Stat(exe)
	if err != nil {
		return "", err
	}

	slog.Info("下载新版本 v"+about.Latest, "url", about.DownloadUrl)
	resp, err := httpc.Get(about.DownloadUrl).SetTimeout(10 * time.Minute).Do()
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if err := resp.AssertStatus(); err != nil {
		return "", err
	}

	temp := exe + ".tmp"
	file, err := os.OpenFile(temp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, stat.Mode().Perm())
	if err != nil {
		return "", err
	}
	defer os.Remove(temp)
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), resp.Body)
	if err = errors.Join(err, file.Sync(), file.Close()); err != nil {
		return "", err
	}
	if size != about.Size {
		return "", errors.New("下载出现问题")
	}
	if hex.EncodeToString(hash.Sum(nil)) != about.Sha256 {
		return "", errors.New("更新文件的 sha256 不匹配")
	}
	if err := os.Rename(temp, exe); err != nil {
		return "", err
	}
	return exe, nil
}
