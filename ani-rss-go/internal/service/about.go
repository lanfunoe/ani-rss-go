// Package service — 关于信息
package service

import (
	"cmp"
	"runtime/debug"

	"ani-rss-go/internal/buildinfo"
	"ani-rss-go/internal/entity"
)

// About 版本与构建信息，优先使用 -ldflags 注入值
func About() *entity.About {
	commit := buildinfo.Commit
	if commit == "" {
		commit = "unknown"
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" {
					commit = s.Value
				}
			}
		}
	}
	return &entity.About{
		Version: buildinfo.Version,
		GitInfo: entity.GitInfo{
			Branch:        cmp.Or(buildinfo.Branch, "dev"),
			CommitId:      commit,
			ShortCommitId: commit[:min(len(commit), 7)],
		},
	}
}
