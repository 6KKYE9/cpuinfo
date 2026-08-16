package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// Info 是收集到的 CPU 信息。
type Info struct {
	OS         string
	Arch       string
	Logical    int // 逻辑核数
	GoMaxProcs int
}

func main() {
	info := collect()
	fmt.Printf("系统:    %s/%s\n", info.OS, info.Arch)
	fmt.Printf("逻辑核:  %d\n", info.Logical)
	fmt.Printf("GOMAXPROCS: %d\n", info.GoMaxProcs)

	// Linux 上再从 /proc/cpuinfo 抠型号
	if info.OS == "linux" {
		if model := linuxModelName("/proc/cpuinfo"); model != "" {
			fmt.Printf("型号:    %s\n", model)
		}
	}
}

func collect() Info {
	return Info{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		Logical:    runtime.NumCPU(),
		GoMaxProcs: runtime.GOMAXPROCS(0),
	}
}

// linuxModelName 从 /proc/cpuinfo 取第一个 "model name"。
func linuxModelName(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return modelNameFromData(string(data))
}

// modelNameFromData 从内容里抠 model name，便于测试。
func modelNameFromData(data string) string {
	for _, line := range strings.Split(data, "\n") {
		if strings.HasPrefix(line, "model name") {
			idx := strings.Index(line, ":")
			if idx < 0 {
				continue
			}
			return strings.TrimSpace(line[idx+1:])
		}
	}
	return ""
}
