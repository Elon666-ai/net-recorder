package recorder

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/abema/go-mp4"
	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4"
	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4/seekablebuffer"

	"mediamtx/comm/tasks"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
)

func writeInit(f io.Writer, tracks []*formatFMP4Track) error {
	fmp4Tracks := make([]*fmp4.InitTrack, len(tracks))
	for i, track := range tracks {
		fmp4Tracks[i] = track.initTrack
	}

	init := fmp4.Init{
		Tracks: fmp4Tracks,
	}

	var buf seekablebuffer.Buffer
	err := init.Marshal(&buf)
	if err != nil {
		return err
	}

	_, err = f.Write(buf.Bytes())
	return err
}

/*
目前MP4文件中的结构是这样的：
[ftyp][mdat: 视频数据][moov: 元数据]
默认情况下，moov 是在文件结尾，播放器必须等整个文件加载完，才能播放。
使用 faststart 后，结构变为：
[ftyp][moov][mdat]，播放器可以边下边播，适用于网页或流媒体环境（如 HTML5 <video> 标签）。
*/
func writeDuration(f io.ReadWriteSeeker, d time.Duration) error {
	_, err := f.Seek(0, io.SeekStart)
	if err != nil {
		return err
	}

	// check and skip ftyp header and content
	buf := make([]byte, 8)
	_, err = io.ReadFull(f, buf)
	if err != nil {
		return err
	}

	if !bytes.Equal(buf[4:], []byte{'f', 't', 'y', 'p'}) {
		return fmt.Errorf("ftyp box not found")
	}

	ftypSize := uint32(buf[0])<<24 | uint32(buf[1])<<16 | uint32(buf[2])<<8 | uint32(buf[3])
	_, err = f.Seek(int64(ftypSize), io.SeekStart) //skip field:ftyp+content(content is mdat?)
	if err != nil {
		return err
	}

	// check and skip moov header
	_, err = io.ReadFull(f, buf)
	if err != nil {
		return err
	}

	if !bytes.Equal(buf[4:], []byte{'m', 'o', 'o', 'v'}) {
		return fmt.Errorf("moov box not found")
	}

	moovSize := uint32(buf[0])<<24 | uint32(buf[1])<<16 | uint32(buf[2])<<8 | uint32(buf[3])
	moovPos, err := f.Seek(8, io.SeekCurrent)
	if err != nil {
		return err
	}

	var mvhd mp4.Mvhd
	_, err = mp4.Unmarshal(f, uint64(moovSize-8), &mvhd, mp4.Context{})
	if err != nil {
		return err
	}

	mvhd.DurationV0 = uint32(d / time.Millisecond)
	_, err = f.Seek(moovPos, io.SeekStart)
	if err != nil {
		return err
	}

	_, err = mp4.Marshal(f, &mvhd, mp4.Context{})
	if err != nil {
		return err
	}

	return nil
}

type formatFMP4Segment struct {
	f        *formatFMP4
	startDTS time.Duration
	startNTP time.Time

	path    string
	fi      *os.File
	curPart *formatFMP4Part
	endDTS  time.Duration
}

func (s *formatFMP4Segment) initialize() {
	s.endDTS = s.startDTS
}

func (s *formatFMP4Segment) close(code string, isUpload bool) error {
	var err error = nil

	if s.curPart != nil {
		err = s.curPart.close()
	}

	if s.fi != nil {
		tracer.LogDebug(tracer.ID_APP, "closing segment %s, code=%s, isUpload=%v", s.path, code, isUpload)

		// write overall duration in the header to speed up the playback server
		duration := s.endDTS - s.startDTS
		err2 := writeDuration(s.fi, duration)
		if err == nil {
			err = err2
		}

		err2 = s.fi.Close()
		if err == nil {
			err = err2
		}

		if err2 == nil {
			s.f.ri.onSegmentComplete(s.path, duration)
		}

		// fInfo, err := os.Stat(s.f.ri.savepath)
		// if err == nil && fInfo.Size() > 1024 {
		// 	code := fmt.Sprintf("%s-%04d", time.Now().Format("20060102"), utils.GetSeqNum(s.f.ri.pathName))
		// 	newpath := utils.GetNewFilepath(s.f.ri.savepath, code)
		// 	os.Rename(s.f.ri.savepath, newpath)
		// 	// utils.CopyFile(newpath, s.f.ri.savepath)
		// 	// tracer.LogDebug(tracer.ID_APP, "copy %s --> %s", s.f.ri.savepath, newpath)

		// 	models.SubRecordFileCount()
		// 	// tracer.LogDebug(tracer.ID_APP, "sub %s, recFiles=%d", newpath, n)

		// 	tasks.UploadRecordFileToAws(utils.S3_UPLOAD_RECORD_FILE, newpath)
		// }
		if len(code) > 1 {
			newpath := utils.GetNewFilepath(s.f.ri.savepath, code)
			ex := exec.Command("ffmpeg", "-loglevel", "fatal", "-i", s.f.ri.savepath, "-movflags", "faststart", "-c", "copy", "-f", "mp4", newpath)
			err = ex.Run()
			tracer.LogTrace(tracer.ID_APP, "%s movflags faststart. %v", newpath, err)
			os.Remove(s.f.ri.savepath)

			var dur int = int(time.Now().UnixMilli() - s.f.ri.splitStartTS)
			fInfo, err := os.Stat(newpath)
			if isUpload && err == nil && fInfo.Size() > 1024 {
				tasks.MsgToUploader(utils.S3_UPLOAD_RECORD_FILE, newpath, s.f.ri.game, s.f.ri.round, dur/1000)
				tracer.LogDebug(tracer.ID_APP, "save-record: %s, %s, size=%d, dur=%d ms", code, filepath.Base(newpath), fInfo.Size(), dur)

				//if (fInfo.Size() < 10<<10<<10 || dur < 30000) && utils.GetRunEnv() == "prod" {
				//	errMsg := fmt.Sprintf("Exception: %s too short! size=%d MB, dur=%d s", filepath.Base(newpath), fInfo.Size()>>10>>10, dur/1000)
				//	// go services.SendMsgToLark(errMsg)
				//	go services.MsgToNotifier(&models.StatRecordBody{
				//		GameTypeId: s.f.ri.game,
				//		GameRound:  s.f.ri.round,
				//		IsSucceed:  false,
				//		Reason:     errMsg,
				//	})
				//}
			}
		}

	}

	return err
}

func (s *formatFMP4Segment) write(track *formatFMP4Track, sample *sample, dts time.Duration) error {
	endDTS := dts + timestampToDuration(int64(sample.Duration), int(track.initTrack.TimeScale))
	if endDTS > s.endDTS {
		s.endDTS = endDTS
	}

	if s.curPart == nil {
		s.curPart = &formatFMP4Part{
			s:              s,
			sequenceNumber: s.f.nextSequenceNumber,
			startDTS:       dts,
		}
		s.curPart.initialize()
		s.f.nextSequenceNumber++
	} else if s.curPart.duration() >= s.f.ri.partDuration {
		err := s.curPart.close()
		s.curPart = nil

		if err != nil {
			return err
		}

		s.curPart = &formatFMP4Part{
			s:              s,
			sequenceNumber: s.f.nextSequenceNumber,
			startDTS:       dts,
		}
		s.curPart.initialize()
		s.f.nextSequenceNumber++
	}

	return s.curPart.write(track, sample, dts)
}
