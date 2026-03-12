package tasks

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"mediamtx/comm/models"
	"mediamtx/comm/services"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
)

var UploaderWaitGroup sync.WaitGroup

type UploadMsgPack struct {
	Act       string
	Filename  string
	Game      string
	Round     string
	Duration  int
	IsSucceed bool
	Reason    string
}

var ChanUploader chan *UploadMsgPack

func MsgToUploader(act string, filename, game, round string, dur int) {
	if len(ChanUploader) < cap(ChanUploader) {
		ChanUploader <- &UploadMsgPack{
			Act:      act,
			Filename: filename,
			Game:     game,
			Round:    round,
			Duration: dur,
		}
	}
}

/*
将 MP4 文件中的 “moov atom”元数据 移动到文件的开头。
🔍 为什么重要：
MP4 文件中的结构是这样的：
[ftyp][mdat: 视频数据][moov: 元数据]
默认情况下，moov 是在文件结尾，播放器必须等整个文件加载完，才能播放。
使用 faststart 后，结构变为：
[ftyp][moov][mdat]，播放器可以边下边播，适用于网页或流媒体环境（如 HTML5 <video> 标签）。
*/
func UploaderMainThread(homeDir string) {
	defer tracer.TryException()
	defer UploaderWaitGroup.Done()
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(300 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			//如果aws cp失败，sync总会确保成功!
			if models.CheckIfAwsMinioConfigured() {
				go services.AwsMinioSync()
			} else {
				go services.AwsS3Sync()
			}

		case msg, ok := <-ChanUploader:
			if !ok {
				continue
			}
			tracer.LogTrace(tracer.ID_APP, "recv a upload msg. %+v", msg)
			go uploadProcess(msg)

		case <-interrupt:
			fmt.Println("----------interrupt UploaderMainThread to break--------------")
			return
		}
	}
}

func uploadProcess(msg *UploadMsgPack) {

	switch msg.Act {
	case utils.S3_UPLOAD_RECORD_FILE, utils.S3_UPLOAD_SNAPSHOT_FILE, utils.S3_UPLOAD_SCREENSHOT_FILE:
		if models.CheckIfAwsMinioConfigured() {
			services.AwsMinioUpload(msg.Filename, msg.Game, msg.Round, msg.Duration)
		} else {
			services.AwsS3Upload(msg.Filename, msg.Game, msg.Round, msg.Duration)
		}
	default:
		tracer.LogWarn(tracer.ID_APP, "unknown msg. %+v", msg.Act)
	}

}
