// Package service — AniBT 番剧浏览
package service

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"

	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/httpc"
	"ani-rss-go/internal/utils"
)

const aniBTHost = "https://anibt.net"

type aniBTSeasons struct {
	CurrentSeason    string           `json:"currentSeason"`
	RequestedSeason  string           `json:"requestedSeason"`
	AvailableSeasons []string         `json:"availableSeasons"`
	ByWeekday        []aniBTByWeekday `json:"byWeekday"`
}

type aniBTByWeekday struct {
	Animes       []aniBTAnime `json:"animes"`
	WeekdayLabel string       `json:"weekdayLabel"`
}

type aniBTAnime struct {
	BgmId           entity.FlexString `json:"bgmId"`
	Cover           string            `json:"cover"`
	Rating          float64           `json:"rating"`
	Title           aniBTTitle        `json:"title"`
	RssReleaseCount int               `json:"rssReleaseCount"`
}

type aniBTTitle struct {
	Chinese string `json:"chinese"`
	Primary string `json:"primary"`
	Romaji  string `json:"romaji"`
}

type aniBTGroup struct {
	GroupId       string      `json:"groupId"`
	Slug          string      `json:"slug"`
	Name          string      `json:"name"`
	LastUpdatedAt int64       `json:"lastUpdatedAt"`
	Items         []aniBTItem `json:"items"`
}

type aniBTItem struct {
	Magnet      string `json:"magnet"`
	PublishedAt int64  `json:"publishedAt"`
	Title       string `json:"title"`
	Size        int64  `json:"size"`
}

const aniBTCoverVariant = "/v4/w360.webp"

// aniBTCoverURL 使用官网海报的 360 宽缩放版本，原图过大会导致缩小后断线
func aniBTCoverURL(cover string) string {
	u, err := url.Parse(cover)
	if err != nil || u.Path == "" || strings.HasSuffix(u.Path, aniBTCoverVariant) {
		return cover
	}
	u.Path = strings.TrimSuffix(u.Path, path.Ext(u.Path)) + aniBTCoverVariant
	return u.String()
}

// aniBTCatalog 获取 AniBT 番剧目录，按评分排序并标记已订阅
func aniBTCatalog(query *RssSourceQuery) (*RssSourceCatalog, error) {
	season, bgmId := query.Season, ""
	if query.BgmUrl != "" {
		bgmId = entity.SubjectIdFromUrl(query.BgmUrl)
	}
	if query.Text != "" {
		season, bgmId = "", ""
	}
	params := url.Values{}
	params.Set("season", season)
	params.Set("bgmId", bgmId)
	params.Set("query", query.Text)

	out := struct {
		Data aniBTSeasons `json:"data"`
	}{}
	if err := aniBTGet("/api/seasons/anime?"+params.Encode(), &out); err != nil {
		return nil, err
	}
	data := out.Data

	currentSeason := cmp.Or(data.RequestedSeason, data.CurrentSeason)
	seasons := make([]RssSourceSeason, 0, len(data.AvailableSeasons))
	for _, s := range data.AvailableSeasons {
		seasons = append(seasons, RssSourceSeason{Value: s, Label: s, Selected: s == currentSeason})
	}

	bgmIdSet := subscribedBgmIds()
	weeks := make([]RssSourceWeek, 0, len(data.ByWeekday))
	for _, weekday := range data.ByWeekday {
		animes := make([]RssSourceAnime, 0, len(weekday.Animes))
		for _, anime := range weekday.Animes {
			if query.Text == "" && anime.RssReleaseCount <= 0 {
				continue
			}
			id := string(anime.BgmId)
			animeURL := ""
			if id != "" {
				animeURL = aniBTHost + "/anime/" + id
			}
			animes = append(animes, RssSourceAnime{
				ID:     id,
				BgmId:  id,
				BgmUrl: bgmSubjectURL(id),
				URL:    animeURL,
				Title:  cmp.Or(anime.Title.Primary, anime.Title.Chinese, anime.Title.Romaji),
				Cover:  aniBTCoverURL(anime.Cover),
				Score:  anime.Rating,
				Exists: bgmIdSet[id],
			})
		}
		if len(animes) == 0 {
			continue
		}
		slices.SortStableFunc(animes, func(a, b RssSourceAnime) int {
			return cmp.Compare(b.Score, a.Score)
		})
		weeks = append(weeks, RssSourceWeek{WeekLabel: weekday.WeekdayLabel, Items: animes})
	}
	slices.SortStableFunc(weeks, func(a, b RssSourceWeek) int {
		return cmp.Compare(weekOrder(a.WeekLabel), weekOrder(b.WeekLabel))
	})
	return &RssSourceCatalog{
		Source:        string(RssSourceAniBT),
		RssType:       "ani-bt",
		CurrentSeason: currentSeason,
		Seasons:       seasons,
		Weeks:         weeks,
		TotalItem:     countAnime(weeks),
	}, nil
}

// aniBTGroups 获取番剧的字幕组列表
func aniBTGroups(bgmId string) ([]RssSourceGroup, error) {
	out := struct {
		Data struct {
			Groups []aniBTGroup `json:"groups"`
		} `json:"data"`
	}{}
	if err := aniBTGet("/api/anime/groups?bgmId="+url.QueryEscape(bgmId), &out); err != nil {
		return nil, err
	}
	groups := make([]RssSourceGroup, 0, len(out.Data.Groups))
	for _, group := range out.Data.Groups {
		rss := fmt.Sprintf("%s/rss/anime.xml?bgmId=%s&groupSlug=%s", aniBTHost, bgmId, group.Slug)
		items := make([]RssSourceItem, 0, len(group.Items))
		titles := make([]string, 0, len(group.Items))
		for _, item := range group.Items {
			items = append(items, RssSourceItem{
				Title:       item.Title,
				Magnet:      item.Magnet,
				Size:        item.Size,
				FormatSize:  utils.FormatSize(item.Size, true),
				PublishedAt: epochTime(item.PublishedAt),
			})
			titles = append(titles, item.Title)
		}
		groups = append(groups, RssSourceGroup{
			ID:            group.GroupId,
			Name:          group.Name,
			Rss:           rss,
			BgmId:         bgmId,
			BgmUrl:        bgmSubjectURL(bgmId),
			AnimeKey:      cmp.Or(bgmId, rss),
			LastUpdatedAt: epochTime(group.LastUpdatedAt),
			Items:         items,
			GroupRegex:    toGroupRegex(titles),
		})
	}
	return groups, nil
}

func aniBTGet(path string, out any) error {
	resp, err := httpc.Get(aniBTHost + path).Do()
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := resp.AssertStatus(); err != nil {
		return err
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
