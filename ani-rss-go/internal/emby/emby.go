// Package emby Emby / Jellyfin 服务端接口
package emby

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"ani-rss-go/internal/buildinfo"
	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/httpc"
)

// Views 获取媒体库列表
func Views(host, apiKey string) ([]entity.EmbyView, error) {
	if host == "" {
		return nil, errors.New("embyHost 为空")
	}
	if apiKey == "" {
		return nil, errors.New("embyApiKey 为空")
	}
	resp, err := httpc.Get(strings.TrimRight(host, "/")+"/Library/MediaFolders").
		Set("Authorization", fmt.Sprintf(`MediaBrowser Token="%s", Client="ani-rss-go", Version="%s"`, apiKey, buildinfo.Version)).
		Do()
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if err := resp.AssertStatus(); err != nil {
		return nil, fmt.Errorf("embyHost 响应异常: %d", resp.StatusCode)
	}
	out := struct {
		Items []struct {
			ID   string `json:"Id"`
			Name string `json:"Name"`
		} `json:"Items"`
	}{}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	views := make([]entity.EmbyView, 0, len(out.Items))
	for _, item := range out.Items {
		views = append(views, entity.EmbyView{ID: item.ID, Name: item.Name})
	}
	return views, nil
}

// Refresh 逐个扫描媒体库，单个媒体库响应异常时记录日志并继续
func Refresh(host, apiKey string, views []entity.EmbyView) error {
	host = strings.TrimRight(host, "/")

	// 根据公开系统信息中的产品名称判断服务端是否为 Jellyfin
	resp, err := httpc.Get(host+"/System/Info/Public").
		Set("Authorization", fmt.Sprintf(`MediaBrowser Token="%s", Client="ani-rss-go", Version="%s"`, apiKey, buildinfo.Version)).
		Do()
	if err != nil {
		return err
	}
	var info struct {
		ProductName string `json:"ProductName"`
	}
	err = errors.Join(resp.AssertStatus(), json.NewDecoder(resp.Body).Decode(&info))
	resp.Body.Close()
	if err != nil {
		return fmt.Errorf("获取 Emby 系统信息失败: %w", err)
	}
	// Emby 的刷新接口带 /emby 前缀，Jellyfin 没有
	refreshPrefix := host + "/emby/Items/"
	if info.ProductName == "Jellyfin Server" {
		refreshPrefix = host + "/Items/"
	}

	query := "Recursive=true&ImageRefreshMode=Default&MetadataRefreshMode=Default&ReplaceAllImages=false&ReplaceAllMetadata=false"
	for _, view := range views {
		resp, err := httpc.Post(refreshPrefix+view.ID+"/Refresh?"+query).
			Set("Authorization", fmt.Sprintf(`MediaBrowser Token="%s", Client="ani-rss-go", Version="%s"`, apiKey, buildinfo.Version)).
			Do()
		if err != nil {
			return err
		}
		resp.Body.Close()
		if err := resp.AssertStatus(); err != nil {
			slog.Error("扫描 Emby 媒体库出错", "id", view.ID, "name", view.Name, "status", resp.StatusCode)
			continue
		}
		slog.Info("正在扫描 Emby 媒体库", "id", view.ID, "name", view.Name)
	}
	return nil
}
