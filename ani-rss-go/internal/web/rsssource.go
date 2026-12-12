package web

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"ani-rss-go/internal/service"
)

func handleRssSourceList(c *gin.Context) {
	in, okBind := bind[service.RssSourceQuery](c)
	if !okBind {
		return
	}
	source, err := service.ParseRssSourceType(in.Source)
	if err != nil {
		fail(c, err)
		return
	}
	data, err := service.RssSourceList(source, in)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}

func handleRssSourceGroups(c *gin.Context) {
	in, okBind := bind[service.RssSourceGroupQuery](c)
	if !okBind {
		return
	}
	source, err := service.ParseRssSourceType(in.Source)
	if err != nil {
		fail(c, err)
		return
	}
	if strings.TrimSpace(in.ID) == "" {
		fail(c, errors.New("番剧查询凭证 id 不能为空"))
		return
	}
	data, err := service.RssSourceGroups(source, in.ID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, data)
}
