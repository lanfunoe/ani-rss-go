// Package service — 运行环境信息
package service

import (
	"math"
	"runtime"
	"runtime/metrics"
	"time"

	"ani-rss-go/internal/entity"
)

// startTime 进程启动时间
var startTime = time.Now()

// GetRuntimeInfo 采集 Go 运行时的版本、内存、协程与 GC 信息
func GetRuntimeInfo() *entity.RuntimeInfo {
	samples := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/heap/goal:bytes"},
		{Name: "/memory/classes/total:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
		{Name: "/memory/classes/heap/stacks:bytes"},
		{Name: "/memory/classes/os-stacks:bytes"},
		{Name: "/gc/gomemlimit:bytes"},
		{Name: "/sched/goroutines:goroutines"},
		{Name: "/sched/threads/total:threads"},
		{Name: "/sched/gomaxprocs:threads"},
		{Name: "/gc/gogc:percent"},
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/cpu/classes/gc/total:cpu-seconds"},
	}
	metrics.Read(samples)
	values := make(map[string]metrics.Value, len(samples))
	for _, s := range samples {
		values[s.Name] = s.Value
	}
	// 当前运行时不支持的指标取 0
	u := func(name string) uint64 {
		if v := values[name]; v.Kind() == metrics.KindUint64 {
			return v.Uint64()
		}
		return 0
	}

	// 未设置 GOMEMLIMIT 时为 math.MaxInt64
	memoryLimit := u("/gc/gomemlimit:bytes")
	if memoryLimit == math.MaxInt64 {
		memoryLimit = 0
	}
	var gcCPUTime int64
	if v := values["/cpu/classes/gc/total:cpu-seconds"]; v.Kind() == metrics.KindFloat64 {
		gcCPUTime = int64(v.Float64() * 1000)
	}
	timezone := time.Now().Format("UTC-07:00")
	if name := time.Local.String(); name != "Local" {
		timezone = name + " (" + timezone + ")"
	}

	return &entity.RuntimeInfo{
		GoVersion:   runtime.Version(),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		NumCPU:      runtime.NumCPU(),
		GoMaxProcs:  u("/sched/gomaxprocs:threads"),
		Timezone:    timezone,
		StartTime:   startTime.UnixMilli(),
		Uptime:      time.Since(startTime).Milliseconds(),
		HeapAlloc:   u("/memory/classes/heap/objects:bytes"),
		HeapGoal:    u("/gc/heap/goal:bytes"),
		Memory:      u("/memory/classes/total:bytes") - u("/memory/classes/heap/released:bytes"),
		Stack:       u("/memory/classes/heap/stacks:bytes") + u("/memory/classes/os-stacks:bytes"),
		MemoryLimit: memoryLimit,
		Goroutines:  u("/sched/goroutines:goroutines"),
		Threads:     u("/sched/threads/total:threads"),
		// 关闭 GC 时运行时返回 -1 的无符号形式
		GOGC:      int64(u("/gc/gogc:percent")),
		GCCount:   u("/gc/cycles/total:gc-cycles"),
		GCCPUTime: gcCPUTime,
	}
}
