package tasks

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"mediamtx/comm/models"
	"mediamtx/comm/tracer"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

var MonitorWaitGroup sync.WaitGroup

func MonitorMainThread() {
	defer tracer.TryException()
	defer MonitorWaitGroup.Done()
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	today := time.Now().Day()
	lastDay := today

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			workers := len(GetActiveStreams())
			sids := len(models.GetOnlineSids())
			numGoroutine := runtime.NumGoroutine()
			// CPU / Mem
			percs, _ := cpu.Percent(0, false)
			memStat, _ := mem.VirtualMemory()
			cpuV := 0.0
			if len(percs) > 0 {
				cpuV = percs[0]
			}
			cpuText := fmt.Sprintf("CPU: %.1f%%", cpuV)
			memText := fmt.Sprintf("Memory: %.1f%% (%d MB)",
				memStat.UsedPercent,
				memStat.Used/1024/1024,
			)
			tracer.LogDebug(tracer.ID_APP, "sids=%d, workers=%d, numGoroutine=%d, ffmpeg=%d, %s, %s",
				sids, workers, numGoroutine, models.GetFfmpegCount(), cpuText, memText)

			now := time.Now()
			today = now.Day()
			if today != lastDay {
				tracer.LogInfo(tracer.ID_APP, "reset seqNum for disconnection recording file at %v", now)
				// for _, sid := range models.GetOnlineSids() {
				// 	utils.ResetSeqNum(sid)
				// }
				tracer.LogWarn(tracer.ID_APP, "restart Ingesting process to update txSecret!")
				RestartAllIngest()

				lastDay = today
			}

		case <-interrupt:
			fmt.Println("----------interrupt MonitorMainThread to break--------------")
			// stop receiving further signals
			signal.Stop(interrupt)
			return
		}
	}
}
