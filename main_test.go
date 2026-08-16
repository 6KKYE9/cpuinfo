package main

import (
	"runtime"
	"testing"
)

func TestCollect(t *testing.T) {
	info := collect()
	if info.OS != runtime.GOOS || info.Arch != runtime.GOARCH {
		t.Fatal("OS/Arch 该和 runtime 一致")
	}
	if info.Logical <= 0 {
		t.Fatal("逻辑核数应大于 0")
	}
	if info.GoMaxProcs <= 0 {
		t.Fatal("GOMAXPROCS 应大于 0")
	}
}

func TestLinuxModelName(t *testing.T) {
	// 用一份假 /proc/cpuinfo 验证解析
	fake := "processor\t: 0\nmodel name\t: Fake CPU @ 3.0GHz\n\nprocessor\t: 1\n"
	if got := modelNameFromData(fake); got != "Fake CPU @ 3.0GHz" {
		t.Fatalf("解析型号不对: %q", got)
	}
}
