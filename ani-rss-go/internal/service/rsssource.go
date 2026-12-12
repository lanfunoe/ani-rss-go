// Package service — 统一 RSS 数据源（Mikan / AniBT / AnimeGarden）
package service

import (
	"fmt"
	"time"

	"ani-rss-go/internal/entity"
)

// RssSourceType 番剧 RSS 数据源标识
type RssSourceType string

const (
	RssSourceMikan       RssSourceType = "mikan"
	RssSourceAniBT       RssSourceType = "anibt"
	RssSourceAnimeGarden RssSourceType = "ag"
)

func ParseRssSourceType(source string) (RssSourceType, error) {
	switch t := RssSourceType(source); t {
	case RssSourceMikan, RssSourceAniBT, RssSourceAnimeGarden:
		return t, nil
	}
	return "", fmt.Errorf("不支持的数据源: %q，可选值: mikan、anibt、ag", source)
}

// RssSourceQuery 番剧目录查询参数
type RssSourceQuery struct {
	Source string `json:"source"`
	// Text 关键词，Mikan 支持 "id: 1234" 精准查询
	Text string `json:"text"`
	// Season 季度，Mikan 如 "2026 春"，AniBT 如 "2026-spring"
	Season string `json:"season"`
	BgmUrl string `json:"bgmUrl"`
}

// RssSourceGroupQuery 字幕组查询参数
type RssSourceGroupQuery struct {
	Source string `json:"source"`
	// ID 目录中番剧的 id：Mikan 为详情页 URL，AniBT/AG 为 bgmId
	ID string `json:"id"`
}

// RssSourceCatalog 番剧目录
type RssSourceCatalog struct {
	Source string `json:"source"`
	// RssType 对应订阅的 type（mikan / ani-bt / anime-garden）
	RssType       string            `json:"rssType"`
	CurrentSeason string            `json:"currentSeason"`
	Seasons       []RssSourceSeason `json:"seasons"`
	Weeks         []RssSourceWeek   `json:"weeks"`
	TotalItem     int               `json:"totalItem"`
}

// RssSourceSeason 季度选项
type RssSourceSeason struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	Selected bool   `json:"selected"`
}

// RssSourceWeek 按星期分组的番剧
type RssSourceWeek struct {
	WeekLabel string           `json:"weekLabel"`
	Items     []RssSourceAnime `json:"items"`
}

// RssSourceAnime 番剧条目
type RssSourceAnime struct {
	ID     string  `json:"id"`
	BgmId  string  `json:"bgmId"`
	BgmUrl string  `json:"bgmUrl"`
	URL    string  `json:"url"`
	Title  string  `json:"title"`
	Cover  string  `json:"cover"`
	Score  float64 `json:"score"`
	Exists bool    `json:"exists"`
}

// RssSourceGroup 字幕组
type RssSourceGroup struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Rss    string `json:"rss"`
	BgmId  string `json:"bgmId"`
	BgmUrl string `json:"bgmUrl"`
	// AnimeKey 批量添加时同一番剧的多个字幕组合并为备用 RSS
	AnimeKey      string            `json:"animeKey"`
	UpdateDay     string            `json:"updateDay"`
	LastUpdatedAt entity.DateTime   `json:"lastUpdatedAt"`
	Items         []RssSourceItem   `json:"items"`
	GroupRegex    entity.GroupRegex `json:"groupRegex"`
}

// RssSourceItem 字幕组资源
type RssSourceItem struct {
	Title       string          `json:"title"`
	Magnet      string          `json:"magnet"`
	Torrent     string          `json:"torrent"`
	Size        int64           `json:"size"`
	FormatSize  string          `json:"formatSize"`
	PublishedAt entity.DateTime `json:"publishedAt"`
}

func RssSourceList(source RssSourceType, query *RssSourceQuery) (*RssSourceCatalog, error) {
	switch source {
	case RssSourceAniBT:
		return aniBTCatalog(query)
	case RssSourceAnimeGarden:
		return animeGardenCatalog(query.BgmUrl)
	}
	return mikanCatalog(query), nil
}

func RssSourceGroups(source RssSourceType, id string) ([]RssSourceGroup, error) {
	switch source {
	case RssSourceAniBT:
		return aniBTGroups(id)
	case RssSourceAnimeGarden:
		return animeGardenGroups(id)
	}
	return mikanGroups(id), nil
}

func bgmSubjectURL(bgmId string) string {
	if bgmId == "" {
		return ""
	}
	return "https://bgm.tv/subject/" + bgmId
}

// epochTime 秒级或毫秒级时间戳转为时间，非正数返回零值
func epochTime(ts int64) entity.DateTime {
	switch {
	case ts <= 0:
		return entity.DateTime{}
	case ts < 1_000_000_000_000:
		return entity.DateTime{Time: time.Unix(ts, 0)}
	}
	return entity.DateTime{Time: time.UnixMilli(ts)}
}

func countAnime(weeks []RssSourceWeek) int {
	total := 0
	for _, week := range weeks {
		total += len(week.Items)
	}
	return total
}
