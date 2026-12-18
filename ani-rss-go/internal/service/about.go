// Package service — 关于信息
package service

import (
	"cmp"

	"ani-rss-go/internal/buildinfo"
	"ani-rss-go/internal/entity"
)

// About 版本与构建信息
func About() *entity.About {
	commit := buildinfo.CommitID()
	return &entity.About{
		Version: buildinfo.Version,
		GitInfo: entity.GitInfo{
			Branch:        cmp.Or(buildinfo.Branch, "dev"),
			CommitId:      commit,
			ShortCommitId: commit[:min(len(commit), 7)],
		},
	}
}
