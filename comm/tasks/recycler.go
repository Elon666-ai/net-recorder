package tasks

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/disk"

	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
)

var RecycleWaitGroup sync.WaitGroup

type SrsWorker struct {
	ctx       context.Context
	ctxCancel func()
	done      chan struct{}
}

func NewSrsWorker() *SrsWorker {
	ctx, cancel := context.WithCancel(context.Background())
	worker := &SrsWorker{
		ctx:       ctx,
		ctxCancel: cancel,
		done:      make(chan struct{}),
	}
	return worker
}

func (a *SrsWorker) Start() {
	go a.run()
}

func (a *SrsWorker) Close() {
	a.ctxCancel()
	<-a.done
}

/*
‌defer语句的执行顺序是后进先出（LIFO）
*/
func (a *SrsWorker) run() {
	defer tracer.TryException()
	defer close(a.done)

	for {
		select {
		case <-a.ctx.Done():
			tracer.LogInfo(tracer.ID_APP, "SrsWorker received cancel signal, exiting...")
			return
		default:
		}

		startTime := time.Now()
		cmd := exec.CommandContext(a.ctx, "bash", "-c", "./srs5dvr -c conf/srs5dvr.conf")
		err := cmd.Start()
		if err != nil {
			tracer.LogWarn(tracer.ID_APP, "Failed to start srs5dvr: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		tracer.LogInfo(tracer.ID_APP, "Started srs5dvr process...")

		cmd.Wait() // 等待进程退出或被 kill
		span := time.Since(startTime).Seconds()

		if a.ctx.Err() != nil {
			tracer.LogDebug(tracer.ID_APP, "SrsWorker exited (context cancelled), elapsed=%.1fs", span)
			return
		}

		tracer.LogWarn(tracer.ID_APP, "srs5dvr exited unexpectedly after %.1fs, restarting...", span)
		time.Sleep(1 * time.Second)
	}
}

func RecycleMainThread() {
	defer tracer.TryException()
	defer RecycleWaitGroup.Done()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	tracer.LogInfo(tracer.ID_APP, "RecycleMainThread started. root=%s", utils.SRS_RECORD_SAVE_PATH)
	startTime := time.Now()
	RecycleDisk(utils.SRS_RECORD_SAVE_PATH, 0)

	ticker := time.NewTicker(120 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			minutes := int(time.Since(startTime).Minutes())
			RecycleDisk(utils.SRS_RECORD_SAVE_PATH, minutes)

		case <-interrupt:
			tracer.LogInfo(tracer.ID_APP, "RecycleMainThread interrupted, exiting...")
			return
		}
	}
}

func RecycleDisk(recordRootPath string, afterMinutes int) {
	var deleteAfterMin int = 24 * 60 * 10

	now := time.Now()
	tracer.LogDebug(tracer.ID_APP, "recycle walks %s", recordRootPath)
	diskInfo, err := disk.Usage(recordRootPath)
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "failed to stat disk.Usage")
		return
	}

	tracer.LogInfo(tracer.ID_APP, "%s disk usage =%0.2f%%", recordRootPath, diskInfo.UsedPercent)
	if diskInfo.UsedPercent >= 90 {
		deleteAfterMin = 5
	} else if diskInfo.UsedPercent > 85 {
		deleteAfterMin = 15
	} else if diskInfo.UsedPercent > 80 {
		deleteAfterMin = 30
	} else if diskInfo.UsedPercent > 70 {
		deleteAfterMin = 60
	}
	tracer.LogInfo(tracer.ID_APP, "delete after %.02d minutes.", deleteAfterMin-afterMinutes)

	filepath.Walk(recordRootPath, func(fpath string, info fs.FileInfo, err error) error { //nolint:errcheck
		if err != nil {
			return err
		}
		if !info.IsDir() {
			if now.Sub(info.ModTime()) > time.Duration(time.Duration(deleteAfterMin)*time.Minute) {
				if utils.IsMP4(fpath) || utils.IsFLV(fpath) {
					tracer.LogDebug(tracer.ID_APP, "recycler removing file: %s", fpath)
					os.Remove(fpath)
				}
			}
		}

		return nil
	})

	// filepath.WalkDir(recordRootPath, func(fpath string, info fs.DirEntry, err error) error { //nolint:errcheck
	// 	if err != nil {
	// 		return err
	// 	}

	// 	if info.IsDir() && fpath != recordRootPath && utils.IsDirEmpty(fpath) {
	// 		tracer.LogDebug(tracer.ID_APP, "removing dir: %s", fpath)
	// 		os.Remove(fpath)
	// 	}

	// 	return nil
	// })

}
