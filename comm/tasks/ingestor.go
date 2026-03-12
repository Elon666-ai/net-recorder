package tasks

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"mediamtx/comm/models"
	"mediamtx/comm/services"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
)

var IngestorWaitGroup sync.WaitGroup
var statusIngestor int32 = 0

var mapStreamIngester map[string]*IngestWorker = make(map[string]*IngestWorker)

// var mapGameStreamWorker map[string]*IngestWorker = make(map[string]*IngestWorker)
var lockGameWorker = &sync.RWMutex{}

type IngestMsgPack struct {
	Act  string
	Sids []string
}

var ChanIngester chan *IngestMsgPack

// ---- 安全的非阻塞发送到 ChanIngester ----
func MsgToIngester(act string, sids []string) {
	// 非阻塞发送：通道满则丢弃并记录日志
	select {
	case ChanIngester <- &IngestMsgPack{Act: act, Sids: sids}:
		// ok
	default:
		tracer.LogWarn(tracer.ID_APP, "ChanIngester full, drop msg: act=%s sids=%v", act, sids)
	}
}

func init() {
	ChanUploader = make(chan *UploadMsgPack, utils.CHAN_MSG_DEPTH)
	ChanIngester = make(chan *IngestMsgPack, utils.CHAN_MSG_DEPTH)
}

// ---- 管理 statusIngestor (设置/清除位) ----
// set bit(s) using CAS loop
func setStatusIngestorBits(bits int32) {
	for {
		old := atomic.LoadInt32(&statusIngestor)
		newv := old | bits
		if atomic.CompareAndSwapInt32(&statusIngestor, old, newv) {
			return
		}
	}
}

func clearStatusIngestorBits(bits int32) {
	for {
		old := atomic.LoadInt32(&statusIngestor)
		newv := old &^ bits // AND NOT
		if atomic.CompareAndSwapInt32(&statusIngestor, old, newv) {
			return
		}
	}
}

type IngestWorker struct {
	ctx       context.Context
	ctxCancel func()

	uri       string
	txUri     string
	app       string
	stream    string
	outDomain string
	done      chan struct{}
	wg        *sync.WaitGroup
}

var numIngestWorker int32 = 0

func GetIngestWorkerCount() int32 {
	return atomic.LoadInt32(&numIngestWorker)
}

func IngestInputs(ingestUris []string) {

	app := "live"
	lockGameWorker.Lock()
	for _, uri := range ingestUris {
		table, stream, view := utils.GetTableStreamView(uri)
		if table == "" || stream == "" {
			tracer.LogWarn(tracer.ID_APP, "IngestInputs invalid uri=%s", uri)
			continue
		}
		sid := fmt.Sprintf("%s/%s", app, stream)
		tracer.LogDebug(tracer.ID_APP, "SetupInputRam. table[%s]=%s,%s", table, sid, uri)
		models.SetIngestInfo(table, uri, sid, view)
		if len(uri) > 5 && len(table) > 0 && len(stream) > 0 && !models.GetNotAlwaysRecord() {
			worker := NewIngester(uri, app, stream, models.GetOutputRtmpServer())
			worker.Start()

			mapStreamIngester[sid] = worker
		}
	}
	lockGameWorker.Unlock()
}

func RestartAllIngest() {

	MsgToIngester(utils.ACT_RESTART_ALL_INGEST, []string{})
}

func IngestMainThread(ingestUris []string) {
	defer tracer.TryException()
	defer IngestorWaitGroup.Done()
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	if len(ingestUris) == 0 {
		return
	}

	tracer.LogDebug(tracer.ID_APP, "NotAlwaysRecord = %v", models.GetNotAlwaysRecord())

	// wait mediamtx-streamer startup!
	time.Sleep(5 * time.Second)

	IngestInputs(ingestUris)
	setStatusIngestorBits(0b0001)
	for {
		select {
		case msg, ok := <-ChanIngester:
			if !ok {
				atomic.AndInt32(&statusIngestor, 0)
				return
			}
			tracer.LogDebug(tracer.ID_APP, "%+v", msg)

			lockGameWorker.Lock()
			switch msg.Act {
			case utils.ACT_RESTART_INGEST:
				for _, sid := range msg.Sids {
					for s, w := range mapStreamIngester {
						if sid == s {
							if w != nil {
								w.Close()
								w = NewIngester(w.uri, w.app, w.stream, w.outDomain)
								w.Start()
								mapStreamIngester[s] = w
							}
						}
					}
				}
			case utils.ACT_RESTART_ALL_INGEST:
				for s, w := range mapStreamIngester {
					if w != nil {
						w.Close()
						w = NewIngester(w.uri, w.app, w.stream, w.outDomain)
						w.Start()
						mapStreamIngester[s] = w
					}
				}
			}
			lockGameWorker.Unlock()

		case <-interrupt:
			fmt.Println("----------interrupt IngestMainThread to break--------------")
			clearStatusIngestorBits(0)
			return
		}
	}
}

// ---- NewIngester 保持不变，但要检查 txUri err 已有 ----
func NewIngester(uri, app, stream string, outDomain string) *IngestWorker {
	ctx, cancel := context.WithCancel(context.Background())
	txUri, err := services.ConvertRTMPURL(uri)
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "ConvertRTMPURL error: %v", err)
	}
	tracer.LogInfo(tracer.ID_APP, "txUri= %s", txUri)

	worker := &IngestWorker{
		ctx:       ctx,
		ctxCancel: cancel,
		uri:       uri,
		txUri:     txUri,
		app:       app,
		stream:    stream,
		outDomain: outDomain,
		done:      make(chan struct{}),
		wg:        &sync.WaitGroup{},
	}
	return worker
}

// ---- 更稳健的 Start / Close ----
func (a *IngestWorker) Start() {
	go a.run()
}

func (a *IngestWorker) Close() {
	// 利用 ctx 取消优雅关闭；run() 在退出时会 close(a.done)
	a.ctxCancel()
	// 等待 run 完成（可选）
	select {
	case <-a.done:
		return
	case <-time.After(10 * time.Second):
		tracer.LogWarn(tracer.ID_APP, "Close timeout waiting for ingest worker to exit: %s/%s", a.app, a.stream)
	}
}

// ---- 核心：安全的 run() 实现 ----
func (a *IngestWorker) run() {
	defer tracer.TryException()
	// 确保在退出时把计数器减回去
	atomic.AddInt32(&numIngestWorker, 1)
	defer atomic.AddInt32(&numIngestWorker, -1)

	defer func() {
		// 标记已完成
		select {
		case <-a.done:
			// already closed
		default:
			close(a.done)
		}
	}()

	tracer.LogDebug(tracer.ID_APP, "ingest worker start: %s/%s -> %s", a.app, a.stream, a.txUri)
	retryInterval := 1

	for {
		// prepare command
		outURL := fmt.Sprintf("%s/%s/%s", a.outDomain, a.app, a.stream)
		cmd := exec.CommandContext(a.ctx, "ffmpeg", "-loglevel", "fatal", "-i", a.txUri, "-c", "copy", "-f", "flv", outURL)

		if err := cmd.Start(); err != nil {
			tracer.LogWarn(tracer.ID_APP, "failed to start ffmpeg for %s/%s: %v", a.app, a.stream, err)
			// wait a bit then retry
			select {
			case <-time.After(time.Duration(retryInterval) * time.Second):
			case <-a.ctx.Done():
				tracer.LogDebug(tracer.ID_APP, "ingest worker context canceled before start completed: %s/%s", a.app, a.stream)
				return
			}
			retryInterval = minInt(retryInterval+2, 60)
			continue
		}

		// waitCh 用于接收 cmd 退出信息
		waitCh := make(chan error, 1)
		go func() {
			waitCh <- cmd.Wait()
		}()

		// monitor process / ctx cancel / wait result
		startTime := time.Now()
		select {
		case <-a.ctx.Done():
			// context canceled: attempt graceful kill (CommandContext should handle), but ensure process exit
			tracer.LogDebug(tracer.ID_APP, "ingest context canceled, killing ffmpeg: %s/%s", a.app, a.stream)
			// try to kill process if still running
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			// wait for goroutine to finish
			<-waitCh
			return

		case err := <-waitCh:
			// process exited (normal or abnormal)
			span := time.Since(startTime).Seconds()
			if err != nil {
				tracer.LogWarn(tracer.ID_APP, "ffmpeg exited for %s/%s err=%v, elapsed=%.0fs", a.app, a.stream, err, span)
			} else {
				tracer.LogDebug(tracer.ID_APP, "ffmpeg exited normally for %s/%s elapsed=%.0fs", a.app, a.stream, span)
			}

			// decide restart/backoff
			if span < 30 {
				// too short -> backoff
				retryInterval = minInt(retryInterval+2, 60)
			} else {
				// restart quickly
				retryInterval = 1
			}

			tracer.LogDebug(tracer.ID_APP, "will restart ingest %s/%s after %d seconds", a.app, a.stream, retryInterval)
			select {
			case <-time.After(time.Duration(retryInterval) * time.Second):
				// continue loop -> restart
			case <-a.ctx.Done():
				return
			}
			// loop to restart
		}
	}
}

// helper
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func RestartIngestApi(sid string) {

	if atomic.LoadInt32(&statusIngestor)&0b0001 == 0 {
		return
	}

	tracer.LogDebug(tracer.ID_APP, "RestartIngestApi(%s)...", sid)
	MsgToIngester(utils.ACT_RESTART_INGEST, []string{sid})
}

func StartGameStream(tableId, gameId, round string) {
	app := gameId

	lockGameWorker.Lock()
	for _, uri := range models.GetUriList(tableId) {
		_, stream, view := utils.GetTableStreamView(uri)
		sid := fmt.Sprintf("%s/%s", app, stream)
		if strings.Contains(sid, gameId) {
			tracer.LogDebug(tracer.ID_APP, "start-ingesting %s. table=%s, game=%s, round=%s, sid=%s", uri, tableId, gameId, round, sid)
			models.SetGameIngestInfo(tableId, gameId, uri, sid, view)
			w := mapStreamIngester[sid]
			if w != nil {
				w.Close()
			}
			w = NewIngester(uri, app, stream, models.GetOutputRtmpServer())
			w.Start()
			mapStreamIngester[sid] = w
		}
	}
	lockGameWorker.Unlock()
}

func StopGameStream(tableId, gameId, round string) {

	time.Sleep(500 * time.Millisecond) //waiting for split recording done.

	lockGameWorker.Lock()
	for sid, worker := range mapStreamIngester {
		if worker != nil && strings.Contains(sid, gameId) {
			tracer.LogDebug(tracer.ID_APP, "stop-ingesting %s. table=%s, game=%s, round=%s, sid=%s", worker.uri, tableId, gameId, round, sid)
			worker.Close()
			mapStreamIngester[sid] = nil
		}
	}
	models.ClrGameIngestInfo(tableId, gameId)
	lockGameWorker.Unlock()
}

// GetActiveStreams 返回当前活跃的推流信息
func GetActiveStreams() []string {
	lockGameWorker.RLock()
	defer lockGameWorker.RUnlock()

	active := []string{}
	for sid, w := range mapStreamIngester {
		if w != nil {
			select {
			case <-w.done:
				// 已经退出
			default:
				// 还在运行
				active = append(active, sid)
			}
		}
	}
	return active
}
