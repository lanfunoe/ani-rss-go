// Package service — 在线主题
package service

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"ani-rss-go/internal/config"
	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/httpc"
	"ani-rss-go/internal/utils"
)

// themesURL 在线主题仓库索引
const themesURL = "https://ani-rss-css.wushuo.top/themes.json"

// Themes 获取在线主题索引，优先使用一天内的本地缓存
func Themes(refresh bool) (*entity.Themes, error) {
	file := filepath.Join(config.ConfigDir(), "themes.json")
	if !refresh {
		if stat, err := os.Stat(file); err == nil && time.Since(stat.ModTime()) < 24*time.Hour {
			var cached entity.Themes
			if data, err := os.ReadFile(file); err == nil && json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	resp, err := httpc.Get(themesURL).Do()
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if err := resp.AssertStatus(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var themes entity.Themes
	if err := json.Unmarshal(data, &themes); err != nil {
		return nil, err
	}
	if err := utils.WriteFileAtomic(file, data, 0o644); err != nil {
		slog.Error("保存主题列表失败", "file", file, "error", err)
	}
	return &themes, nil
}
