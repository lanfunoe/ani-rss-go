// Package buildinfo 构建信息，发布构建通过 -ldflags "-X ani-rss-go/internal/buildinfo.<变量>=<值>" 注入
package buildinfo

import "runtime/debug"

var (
	// Version 版本号，未注入时为 dev
	Version = "dev"
	// Commit 提交 ID，读取请用 CommitID
	Commit = ""
	// Branch 分支名
	Branch = ""
)

// CommitID 优先返回注入的 Commit，其次为 Go 构建信息中的 vcs.revision，均无时为 unknown
func CommitID() string {
	if Commit != "" {
		return Commit
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
	}
	return "unknown"
}
