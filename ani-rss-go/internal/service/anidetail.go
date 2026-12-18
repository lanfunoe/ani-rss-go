// Package service — 订阅详情：汇总 TMDB 元数据与本地视频
package service

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"ani-rss-go/internal/config"
	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/store"
	"ani-rss-go/internal/utils"
)

// AniDetail 订阅详情
type AniDetail struct {
	Ani         *entity.Ani        `json:"ani"`
	Overview    string             `json:"overview"`
	Genres      []string           `json:"genres"`
	SeasonCount int                `json:"seasonCount"`
	Backdrop    string             `json:"backdrop"`
	Logo        string             `json:"logo"`
	Episodes    []AniDetailEpisode `json:"episodes"`
}

// AniDetailEpisode 单集，PlayItem 为空表示未下载
type AniDetailEpisode struct {
	Episode  float64   `json:"episode"`
	Name     string    `json:"name"`
	Overview string    `json:"overview"`
	AirDate  string    `json:"airDate"`
	Runtime  int       `json:"runtime"`
	Still    string    `json:"still"`
	PlayItem *PlayItem `json:"playItem"`
}

// GetAniDetail 获取订阅详情，TMDB 不可用时以 BGM 简介与本地视频补全
func GetAniDetail(id string) (*AniDetail, error) {
	ani := store.FindAni(id)
	if ani == nil {
		return nil, errors.New("订阅不存在")
	}
	detail := tmdbAniDetail(ani)
	detail.Ani = ani
	if detail.Overview == "" {
		if info, err := GetBgmInfo(ani, true); err == nil {
			detail.Overview = info.Summary
		}
	}
	detail.Episodes = attachPlayItems(detail.Episodes, playItems(ani))
	return &detail, nil
}

// tmdbAniDetail 获取并缓存 TMDB 部分，请求失败时仅短暂缓存已取得的数据
func tmdbAniDetail(ani *entity.Ani) AniDetail {
	tmdb := ani.Tmdb
	if tmdb == nil || tmdb.ID == "" {
		return AniDetail{}
	}
	ova := ani.GetOva()
	key := fmt.Sprintf("TMDB_aniDetail:%s:%s:%d:%t:%s", tmdb.ID, tmdb.GroupID, ani.Season, ova, config.Get().TmdbLanguage)
	if v, ok := utils.CacheGet[AniDetail](key); ok {
		return v
	}
	ttl := 10 * time.Minute
	detail, err := getTmdbDetail(tmdb, ova)
	if err != nil {
		slog.Warn("获取 TMDB 详情失败", "tmdbId", tmdb.ID, "error", err)
		utils.Cache.Set(key, AniDetail{}, 10*time.Second)
		return AniDetail{}
	}
	out := AniDetail{
		Overview:    detail.Overview,
		SeasonCount: detail.SeasonCount,
		Backdrop:    tmdbImageURL(detail.BackdropPath, "w1280"),
	}
	for _, g := range detail.Genres {
		out.Genres = append(out.Genres, g.Name)
	}
	if images, err := getTmdbImages(tmdb, ova); err != nil {
		slog.Warn("获取 TMDB 图片失败", "tmdbId", tmdb.ID, "error", err)
		ttl = 10 * time.Second
	} else if len(images.Logos) > 0 {
		out.Logo = tmdbImageURL(images.Logos[0].FilePath, "w500")
	}
	if !ova {
		if season, err := getTmdbSeason(tmdb, ani.Season); err != nil {
			slog.Warn("获取 TMDB 季信息失败", "tmdbId", tmdb.ID, "season", ani.Season, "error", err)
			ttl = 10 * time.Second
		} else {
			for _, ep := range season.Episodes {
				out.Episodes = append(out.Episodes, AniDetailEpisode{
					Episode:  float64(ep.EpisodeNumber),
					Name:     ep.Name,
					Overview: ep.Overview,
					AirDate:  ep.AirDate,
					Runtime:  ep.Runtime,
					Still:    tmdbImageURL(ep.StillPath, "w500"),
				})
			}
		}
	}
	utils.Cache.Set(key, out, ttl)
	return out
}

// attachPlayItems 本地视频关联到同集数的 TMDB 集，同集多余文件或未匹配的单独追加；不修改入参
func attachPlayItems(episodes []AniDetailEpisode, plays []PlayItem) []AniDetailEpisode {
	out := slices.Clone(episodes)
	for _, play := range plays {
		if i := slices.IndexFunc(episodes, func(ep AniDetailEpisode) bool { return ep.Episode == play.Episode }); i >= 0 && out[i].PlayItem == nil {
			out[i].PlayItem = &play
			continue
		}
		out = append(out, AniDetailEpisode{Episode: play.Episode, PlayItem: &play})
	}
	slices.SortStableFunc(out, func(a, b AniDetailEpisode) int {
		return cmp.Compare(a.Episode, b.Episode)
	})
	return out
}
