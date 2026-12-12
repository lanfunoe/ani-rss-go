// Package service — Mikan 番剧与字幕组
package service

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"

	"ani-rss-go/internal/config"
	"ani-rss-go/internal/entity"
	"ani-rss-go/internal/httpc"
	"ani-rss-go/internal/items"
	"ani-rss-go/internal/store"
)

// MikanHost Mikan Host
func MikanHost() string {
	return cmp.Or(strings.TrimRight(config.Get().MikanHost, "/"), "https://mikanani.me")
}

// mikanInfo Mikan 番剧页面信息
type mikanInfo struct {
	URL    string
	Cover  string
	Title  string
	BgmUrl string
	Groups []RssSourceGroup
}

// mikanGetInfo 解析 Mikan Bangumi 页面
func mikanGetInfo(bangumiId string) *mikanInfo {
	host := MikanHost()
	pageURL := host + "/Home/Bangumi/" + bangumiId
	resp, err := httpc.Get(pageURL).Do()
	if err != nil {
		slog.Error("获取 Mikan 页面失败", "error", err)
		return nil
	}
	defer resp.Body.Close()
	if err := resp.AssertStatus(); err != nil {
		slog.Error("获取 Mikan 页面失败", "error", err)
		return nil
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		slog.Error("解析 Mikan 页面失败", "error", err)
		return nil
	}

	info := &mikanInfo{URL: pageURL}
	if cover := doc.Find(".content > img").First(); cover.Length() > 0 {
		src, _ := cover.Attr("src")
		info.Cover = host + src
	}
	if title := doc.Find(".bangumi-title").First(); title.Length() > 0 {
		info.Title = strings.TrimSpace(title.Text())
	}
	info.Groups, info.BgmUrl = parseMikanGroups(doc, host)
	return info
}

// mikanGroups 解析指定 Mikan 页面的字幕组列表
func mikanGroups(pageURL string) []RssSourceGroup {
	resp, err := httpc.Get(pageURL).Do()
	if err != nil {
		slog.Error("获取 Mikan 页面失败", "error", err)
		return []RssSourceGroup{}
	}
	defer resp.Body.Close()
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		slog.Error("解析 Mikan 页面失败", "error", err)
		return []RssSourceGroup{}
	}
	groups, _ := parseMikanGroups(doc, MikanHost())
	for i := range groups {
		titles := make([]string, 0, len(groups[i].Items))
		for _, item := range groups[i].Items {
			titles = append(titles, item.Title)
		}
		groups[i].GroupRegex = toGroupRegex(titles)
	}
	return groups
}

// parseMikanGroups 解析页面中的字幕组行（.leftbar-item），返回字幕组列表与 bgm 链接
func parseMikanGroups(doc *goquery.Document, host string) ([]RssSourceGroup, string) {
	bgmUrl := ""
	doc.Find(".bangumi-info").Each(func(i int, s *goquery.Selection) {
		if strings.Contains(s.Text(), "Bangumi番组计划链接") {
			if a := s.Find("a").First(); a.Length() > 0 {
				href, _ := a.Attr("href")
				bgmUrl = href
			}
		}
	})
	bgmId := entity.SubjectIdFromUrl(bgmUrl)

	groups := []RssSourceGroup{}
	doc.Find(".leftbar-item").Each(func(i int, sg *goquery.Selection) {
		a := sg.Find("a.subgroup-name").First()
		if a.Length() == 0 {
			return
		}
		// 无 data-anchor 的行无法定位 RSS 与资源表格，跳过
		anchor, _ := a.Attr("data-anchor")
		anchor = strings.TrimSpace(anchor)
		if anchor == "" {
			return
		}
		rssHref := ""
		groupItems := []RssSourceItem{}
		var lastUpdatedAt entity.DateTime
		if target := doc.Find(anchor).First(); target.Length() > 0 {
			if rss := target.Find(".mikan-rss").First(); rss.Length() > 0 {
				rssHref, _ = rss.Attr("href")
			}
			// 解析字幕组表格中的条目
			table := target.Next()
			table.Find("tbody tr").Each(func(j int, tr *goquery.Selection) {
				as := tr.Find("a")
				if as.Length() < 3 {
					return
				}
				magnet, _ := as.Eq(1).Attr("data-clipboard-text")
				torrent, _ := as.Eq(2).Attr("href")
				item := RssSourceItem{
					Title:   ownTextOf(as.Eq(0)),
					Magnet:  magnet,
					Torrent: host + torrent,
				}
				if tds := tr.Find("td"); tds.Length() >= 4 {
					item.FormatSize = strings.TrimSpace(tds.Eq(2).Text())
					item.PublishedAt = parseMikanDate(strings.TrimSpace(tds.Eq(3).Text()))
				}
				if item.PublishedAt.After(lastUpdatedAt.Time) {
					lastUpdatedAt = item.PublishedAt
				}
				groupItems = append(groupItems, item)
			})
		}

		rss := host + rssHref
		groups = append(groups, RssSourceGroup{
			ID:            strings.TrimPrefix(anchor, "#"),
			Name:          strings.TrimSpace(a.Text()),
			Rss:           rss,
			BgmId:         bgmId,
			BgmUrl:        bgmUrl,
			AnimeKey:      cmp.Or(items.RssParam(rss, "bangumiId"), bgmId, rss),
			UpdateDay:     strings.TrimSpace(sg.Find(".date").Text()),
			LastUpdatedAt: lastUpdatedAt,
			Items:         groupItems,
		})
	})
	return groups, bgmUrl
}

// parseMikanDate 解析资源发布时间，如 2026/04/06 19:21，失败返回零值
func parseMikanDate(s string) entity.DateTime {
	for _, layout := range []string{"2006/01/02 15:04", "2006/01/02 15:04:05", "2006-01-02 15:04", "2006/01/02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return entity.DateTime{Time: t}
		}
	}
	return entity.DateTime{}
}

// ownTextOf 获取选中元素的直属文本（不含子元素）
func ownTextOf(s *goquery.Selection) string {
	clone := s.Clone()
	clone.Children().Remove()
	return strings.TrimSpace(clone.Text())
}

var mikanIdTailReg = regexp.MustCompile(`\d+(/)?$`)

var mikanIdSearchReg = regexp.MustCompile(`^id: (\d+)$`)

// mikanCatalog 获取 Mikan 番剧目录，并用捐赠缓存补充评分与 BGM ID
func mikanCatalog(query *RssSourceQuery) *RssSourceCatalog {
	var mikanBgmMap map[string]mikanBgm
	var wg sync.WaitGroup
	wg.Go(func() { mikanBgmMap = donateMikanBgm() })
	seasons, weeks := mikanSearch(query.Text, query.Season)
	wg.Wait()

	bgmIdSet := subscribedBgmIds()
	for _, week := range weeks {
		for i := range week.Items {
			item := &week.Items[i]
			if mb, exists := mikanBgmMap[mikanIdTailReg.FindString(item.URL)]; exists {
				item.Score = mb.Score
				item.BgmId = mb.BgmId
				item.Exists = item.Exists || bgmIdSet[mb.BgmId]
			}
			item.BgmUrl = cmp.Or(item.BgmUrl, bgmSubjectURL(item.BgmId))
		}
		slices.SortStableFunc(week.Items, func(a, b RssSourceAnime) int {
			return cmp.Compare(b.Score, a.Score)
		})
	}

	currentSeason := ""
	if i := slices.IndexFunc(seasons, func(s RssSourceSeason) bool { return s.Selected }); i >= 0 {
		currentSeason = seasons[i].Value
	}
	return &RssSourceCatalog{
		Source:        string(RssSourceMikan),
		RssType:       "mikan",
		CurrentSeason: currentSeason,
		Seasons:       seasons,
		Weeks:         weeks,
		TotalItem:     countAnime(weeks),
	}
}

// mikanSearch 解析 mikan 搜索或季度浏览结果，season 形如 "2026 春"
func mikanSearch(text, season string) ([]RssSourceSeason, []RssSourceWeek) {
	// 指定 mikan id
	if m := mikanIdSearchReg.FindStringSubmatch(text); len(m) > 1 {
		animes := []RssSourceAnime{}
		if info := mikanGetInfo(m[1]); info != nil {
			animes = append(animes, RssSourceAnime{
				ID:     info.URL,
				URL:    info.URL,
				BgmUrl: info.BgmUrl,
				Cover:  info.Cover,
				Title:  info.Title,
			})
		}
		return []RssSourceSeason{}, []RssSourceWeek{{WeekLabel: "Search", Items: animes}}
	}

	bangumiIdSet := map[string]bool{}
	for _, ani := range store.ANIList() {
		if id := items.RssParam(ani.URL, "bangumiId"); id != "" {
			bangumiIdSet[id] = true
		}
	}

	// 无关键字且未指定季度时抓取首页（当前季度）
	host := MikanHost()
	pageURL := host
	if strings.TrimSpace(text) != "" {
		pageURL = host + "/Home/Search?searchstr=" + url.QueryEscape(text)
	} else if year, name, found := strings.Cut(season, " "); found {
		pageURL = fmt.Sprintf("%s/Home/BangumiCoverFlowByDayOfWeek?year=%s&seasonStr=%s", host, url.QueryEscape(year), url.QueryEscape(name))
	}
	return mikanScrapePage(pageURL, host, bangumiIdSet)
}

// mikanScrapePage 解析 mikan 搜索/季度浏览页面
func mikanScrapePage(pageURL, host string, bangumiIdSet map[string]bool) ([]RssSourceSeason, []RssSourceWeek) {
	seasons := []RssSourceSeason{}
	weeks := []RssSourceWeek{}
	resp, err := httpc.Get(pageURL).Do()
	if err != nil {
		slog.Error("获取 Mikan 页面失败", "error", err)
		return seasons, weeks
	}
	defer resp.Body.Close()
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		slog.Error("解析 Mikan 页面失败", "error", err)
		return seasons, weeks
	}

	// 季度下拉框
	dateSelect := doc.Find(".date-select").First()
	if dateSelect.Length() > 0 {
		dateText := strings.TrimSpace(dateSelect.Find(".date-text").First().Text())
		// 顶层菜单的每个子项为一个年份，其下的 li 为该年的各季度
		dateSelect.Find(".dropdown-menu").First().Children().Each(func(_ int, child *goquery.Selection) {
			child.Find("li").Each(func(_ int, li *goquery.Selection) {
				a := li.Find("a").First()
				if a.Length() == 0 {
					return
				}
				dataYear, _ := a.Attr("data-year")
				dataSeason, _ := a.Attr("data-season")
				label := dataYear + " " + dataSeason
				seasons = append(seasons, RssSourceSeason{
					Value:    label,
					Label:    label,
					Selected: strings.HasPrefix(dateText, label),
				})
			})
		})
	}

	// 解析条目列表
	parseItems := func(el *goquery.Selection) []RssSourceAnime {
		animes := []RssSourceAnime{}
		if el.Length() == 0 {
			return animes
		}
		el.Find("li").Each(func(_ int, li *goquery.Selection) {
			cover := ""
			if span := li.Find("span").First(); span.Length() > 0 {
				if src, ok := span.Attr("data-src"); ok {
					// 列表为 460 缩略图，改用详情页海报尺寸
					src, _, _ = strings.Cut(src, "?")
					cover = host + src + "?width=460&height=640&format=webp"
				}
			}
			a := li.Find("a").First()
			if a.Length() == 0 {
				return
			}
			href, _ := a.Attr("href")
			href = host + href
			animes = append(animes, RssSourceAnime{
				ID:     href,
				URL:    href,
				Cover:  cover,
				Title:  strings.TrimSpace(a.Text()),
				Exists: bangumiIdSet[mikanIdTailReg.FindString(href)],
			})
		})
		return animes
	}

	skBangumis := doc.Find(".sk-bangumi")
	if skBangumis.Length() == 0 {
		weeks = append(weeks, RssSourceWeek{WeekLabel: "Search", Items: parseItems(doc.Find(".an-ul").First())})
		return seasons, weeks
	}
	skBangumis.Each(func(_ int, sk *goquery.Selection) {
		animes := parseItems(sk)
		if len(animes) == 0 {
			// 番剧为空
			return
		}
		// 星期
		label := ""
		if sk.Children().Length() > 0 {
			label = strings.TrimSpace(sk.Children().Eq(0).Text())
		}
		weeks = append(weeks, RssSourceWeek{WeekLabel: label, Items: animes})
	})
	return seasons, weeks
}

// MikanFillAni 根据字幕组 ID 填充订阅信息
func MikanFillAni(ani *entity.Ani, subgroupId string) error {
	bangumiId := items.RssParam(ani.URL, "bangumiId")
	if bangumiId == "" {
		return nil
	}
	info := mikanGetInfo(bangumiId)
	if info == nil {
		return errors.New("获取 Mikan 信息失败")
	}
	ani.MikanTitle = info.Title
	ani.BgmUrl = info.BgmUrl
	for _, g := range info.Groups {
		if g.ID == subgroupId {
			ani.Subgroup = g.Name
		}
	}
	return nil
}
