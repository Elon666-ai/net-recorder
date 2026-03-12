package models

import (
	"os/exec"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v3/mem"

	"mediamtx/comm/tracer"
)

func GetFfmpegCount() int {
	nFFmpeg, _ := exec.Command("sh", "-c", "ps -x |grep ffmpeg |wc -l").Output()
	count, err := strconv.Atoi(strings.TrimSpace(string(nFFmpeg)))
	if err == nil {
		return count - 1
	}
	tracer.LogWarn(tracer.ID_APP, "GetFfmpegCount,outPut=%s,err:%v", string(nFFmpeg), err)
	return 0
}

func GetUsedMemoryPercent() float64 {
	v, err := mem.VirtualMemory()
	if err == nil {
		return v.UsedPercent
	}
	return 0
}
