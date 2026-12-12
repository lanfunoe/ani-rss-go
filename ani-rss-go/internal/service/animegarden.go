// Package service — AnimeGarden 番剧浏览
package service

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"

	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/httpc"
	"ani-rss-go/internal/utils"
)

const (
	animeGardenHost    = "https://api.animes.garden"
	animeGardenWebHost = "https://animes.garden"
	animeGardenBgmHost = "https://bgm.animes.garden"
)

type animeGardenSubject struct {
	ID        entity.FlexString `json:"id"`
	Name      string            `json:"name"`
	ActivedAt entity.DateTime   `json:"activedAt"`
}

type animeGardenItem struct {
	Title     string             `json:"title"`
	Magnet    string             `json:"magnet"`
	Size      int64              `json:"size"`
	CreatedAt entity.DateTime    `json:"createdAt"`
	Fansub    *animeGardenFansub `json:"fansub"`
}

type animeGardenFansub struct {
	ID   entity.FlexString `json:"id"`
	Name string            `json:"name"`
}

// animeGardenCatalog 获取 AnimeGarden 番剧目录，指定 bgmUrl 时只返回该番剧
func animeGardenCatalog(bgmUrl string) (*RssSourceCatalog, error) {
	catalog := &RssSourceCatalog{
		Source:  string(RssSourceAnimeGarden),
		RssType: "anime-garden",
		Seasons: []RssSourceSeason{},
		Weeks:   []RssSourceWeek{},
	}
	if bgmUrl != "" {
		bgmId := entity.SubjectIdFromUrl(bgmUrl)
		info := bgmInfoBySubjectId(bgmId, false)
		if info == nil {
			return nil, errors.New("获取 bgmInfo 失败!")
		}
		anime := animeGardenAnime(bgmId, GetFinalName(info), info.Image("common"))
		anime.Exists = true
		catalog.Weeks = append(catalog.Weeks, RssSourceWeek{WeekLabel: "搜索", Items: []RssSourceAnime{anime}})
		catalog.TotalItem = 1
		return catalog, nil
	}

	var scores map[string]float64
	var wg sync.WaitGroup
	wg.Go(func() { scores = donateScore("bgm") })

	out := struct {
		Subjects []animeGardenSubject `json:"subjects"`
	}{}
	err := animeGardenGet("/subjects", &out)
	wg.Wait()
	if err != nil {
		return nil, err
	}

	bgmIdSet := subscribedBgmIds()
	weekMap := map[string][]RssSourceAnime{}
	for _, subject := range out.Subjects {
		id := string(subject.ID)
		anime := animeGardenAnime(id, subject.Name, animeGardenBgmHost+"/bangumi/subject/"+id+"/poster.jpeg?quality=common")
		anime.Score = scores[id]
		anime.Exists = bgmIdSet[id]
		label := weekLabels[subject.ActivedAt.Weekday()]
		weekMap[label] = append(weekMap[label], anime)
	}

	for _, label := range weekLabels {
		animes, exists := weekMap[label]
		if !exists {
			continue
		}
		slices.SortStableFunc(animes, func(a, b RssSourceAnime) int {
			return cmp.Compare(b.Score, a.Score)
		})
		catalog.Weeks = append(catalog.Weeks, RssSourceWeek{WeekLabel: label, Items: animes})
	}
	slices.SortStableFunc(catalog.Weeks, func(a, b RssSourceWeek) int {
		return cmp.Compare(weekOrder(a.WeekLabel), weekOrder(b.WeekLabel))
	})
	catalog.TotalItem = countAnime(catalog.Weeks)
	return catalog, nil
}

func animeGardenAnime(bgmId, title, cover string) RssSourceAnime {
	animeURL := ""
	if bgmId != "" {
		animeURL = animeGardenWebHost + "/subject/" + bgmId
	}
	return RssSourceAnime{
		ID:     bgmId,
		BgmId:  bgmId,
		BgmUrl: bgmSubjectURL(bgmId),
		URL:    animeURL,
		Title:  title,
		Cover:  cover,
	}
}

// animeGardenGroups 获取番剧的字幕组列表，按最近更新排序
func animeGardenGroups(bgmId string) ([]RssSourceGroup, error) {
	params := url.Values{}
	params.Set("subject", bgmId)
	params.Set("pageSize", "200")
	params.Set("duplicate", "false")
	out := struct {
		Resources []animeGardenItem `json:"resources"`
	}{}
	if err := animeGardenGet("/resources?"+params.Encode(), &out); err != nil {
		return nil, err
	}

	// 按字幕组聚合资源，排序与更新时间取最新资源
	groupItems := map[string][]RssSourceItem{}
	groups := []RssSourceGroup{}
	for _, item := range out.Resources {
		if item.Fansub == nil {
			continue
		}
		id := string(item.Fansub.ID)
		groupItems[id] = append(groupItems[id], RssSourceItem{
			Title:       item.Title,
			Magnet:      item.Magnet,
			Size:        item.Size,
			FormatSize:  utils.FormatSize(item.Size, true),
			PublishedAt: item.CreatedAt,
		})
		rss := fmt.Sprintf("%s/feed.xml?subject=%s&fansub=%s", animeGardenHost, bgmId, strings.ReplaceAll(item.Fansub.Name, "&", "%26"))
		groups = append(groups, RssSourceGroup{
			ID:            id,
			Name:          item.Fansub.Name,
			Rss:           rss,
			BgmId:         bgmId,
			BgmUrl:        bgmSubjectURL(bgmId),
			AnimeKey:      cmp.Or(bgmId, rss),
			LastUpdatedAt: item.CreatedAt,
		})
	}
	slices.SortStableFunc(groups, func(a, b RssSourceGroup) int {
		return b.LastUpdatedAt.Compare(a.LastUpdatedAt.Time)
	})

	seen := map[string]bool{}
	list := []RssSourceGroup{}
	for _, group := range groups {
		if seen[group.ID] {
			continue
		}
		seen[group.ID] = true
		items := groupItems[group.ID]
		titles := make([]string, 0, len(items))
		for _, item := range items {
			titles = append(titles, item.Title)
		}
		group.Items = items
		group.GroupRegex = toGroupRegex(titles)
		list = append(list, group)
	}
	return list, nil
}

func animeGardenGet(path string, out any) error {
	resp, err := httpc.Get(animeGardenHost + path).Do()
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := resp.AssertStatus(); err != nil {
		return err
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
