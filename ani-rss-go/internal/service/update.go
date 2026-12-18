// Package service — 版本检测与程序更新
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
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

	"ani-rss-go/internal/buildinfo"
	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/httpc"
	"ani-rss-go/internal/utils"
)

var (
	checkUpdateMu sync.Mutex
	// updating 正在更新程序，替换完成后保持为 true 直到重启
	updating atomic.Bool
)

// 发布 Go 版本的 GitHub 仓库
const (
	githubOwner = "lanfunoe"
	githubRepo  = "ani-rss-go"
)

// UpdateResult 发起更新的结果
type UpdateResult int

const (
	UpdateStarted UpdateResult = iota
	UpdateInProgress
	UpdateUnavailable
)

// CheckUpdate 检测 GitHub 最新发布版本，结果缓存一分钟
// 下载信息取与当前平台对应的发布产物 ani-rss-go-<GOOS>-<GOARCH>[v<GOARM>][.exe]
func CheckUpdate() (*entity.UpdateInfo, error) {
	checkUpdateMu.Lock()
	defer checkUpdateMu.Unlock()
	const key = "github#releases-latest"
	if v, ok := utils.CacheGet[*entity.UpdateInfo](key); ok {
		return v, nil
	}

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
	info, err := githubUpdateInfo(githubOwner, githubRepo, filename, buildinfo.Version)
	if err != nil {
		return nil, fmt.Errorf("检测更新失败: %w", err)
	}
	utils.Cache.Set(key, info, time.Minute)
	return info, nil
}

// StartUpdate 下载新版本替换当前程序，3 秒后以相同参数与环境变量原地重启
func StartUpdate() (UpdateResult, error) {
	if !updating.CompareAndSwap(false, true) {
		return UpdateInProgress, nil
	}
	started := false
	defer func() {
		if !started {
			updating.Store(false)
		}
	}()

	info, err := CheckUpdate()
	if err != nil {
		return 0, err
	}
	if !info.Update {
		return UpdateUnavailable, nil
	}
	if runtime.GOOS == "windows" {
		return 0, errors.New("Windows 不支持自动更新，请手动下载新版本")
	}
	slog.Info("开始更新至 v" + info.Latest)
	exe, err := installUpdate(info)
	if err != nil {
		return 0, err
	}
	started = true
	slog.Info("已更新到 v" + info.Latest + "，正在重启")
	go func() {
		time.Sleep(3 * time.Second)
		// 成功时不会返回
		err := syscall.Exec(exe, os.Args, os.Environ())
		slog.Error("重启失败，新版本将在下次启动时生效", "error", err)
		updating.Store(false)
	}()
	return UpdateStarted, nil
}

// installUpdate 下载并校验新版本后原子替换当前程序，返回程序路径
func installUpdate(info *entity.UpdateInfo) (string, error) {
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

	resp, err := httpc.Get(info.DownloadUrl).SetTimeout(10 * time.Minute).Do()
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
	slog.Info(fmt.Sprintf("开始下载更新 v%s，文件大小 %s", info.Latest, info.FormatSize), "url", info.DownloadUrl)
	hash := sha256.New()
	progress := &downloadProgress{version: info.Latest, size: info.Size, lastPercent: -1}
	size, err := io.Copy(io.MultiWriter(file, hash, progress), resp.Body)
	if err = errors.Join(err, file.Sync(), file.Close()); err != nil {
		return "", err
	}
	slog.Info(fmt.Sprintf("更新 v%s 下载结束，开始校验文件", info.Latest))
	if size != info.Size {
		return "", errors.New("下载出现问题")
	}
	if hex.EncodeToString(hash.Sum(nil)) != info.Sha256 {
		return "", errors.New("更新文件的 sha256 不匹配")
	}
	slog.Info(fmt.Sprintf("更新 v%s 下载进度 100%%（%s），文件校验通过", info.Latest, info.FormatSize))
	if err := os.Rename(temp, exe); err != nil {
		return "", err
	}
	return exe, nil
}

// downloadProgress 统计已下载字节数，整数百分比变化时记录进度
type downloadProgress struct {
	version     string
	size        int64
	downloaded  int64
	lastPercent int64
}

func (p *downloadProgress) Write(b []byte) (int, error) {
	p.downloaded += int64(len(b))
	if p.size <= 0 || p.downloaded >= p.size {
		return len(b), nil
	}
	if percent := p.downloaded * 100 / p.size; percent != p.lastPercent {
		p.lastPercent = percent
		slog.Info(fmt.Sprintf("更新 v%s 下载进度 %d%%（%s / %s）", p.version, percent,
			utils.FormatSize(p.downloaded, true), utils.FormatSize(p.size, true)))
	}
	return len(b), nil
}
