package recorder

import (
	"strings"
	"time"

	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4"

	"mediamtx/internal/conf"
	"mediamtx/internal/logger"
	"mediamtx/internal/recordstore"
	"mediamtx/internal/stream"
)

type sample struct {
	*fmp4.Sample
	dts int64
	ntp time.Time
}

type recorderInstance struct {
	pathFormat        string
	savepath          string
	format            conf.RecordFormat
	partDuration      time.Duration
	maxPartSize       conf.StringSize
	segmentDuration   time.Duration
	pathName          string
	stream            *stream.Stream
	onSegmentCreate   OnSegmentCreateFunc
	onSegmentComplete OnSegmentCompleteFunc
	parent            logger.Writer

	pathFormat2 string
	format2     format
	skip        bool

	splitFlag    int
	splitStartTS int64
	table        string
	game         string
	round        string
	recordFile   string

	terminate   chan struct{}
	done        chan struct{}
	lastVideoTS time.Time
	lastAudioTS time.Time
}

// Log implements logger.Writer.
func (ri *recorderInstance) Log(level logger.Level, format string, args ...interface{}) {
	ri.parent.Log(level, format, args...)
}

func (ri *recorderInstance) initialize() {
	ri.pathFormat2 = ri.pathFormat

	ri.pathFormat2 = recordstore.PathAddExtension(
		strings.ReplaceAll(ri.pathFormat2, "%path", ri.pathName),
		ri.format,
	)

	ri.terminate = make(chan struct{})
	ri.done = make(chan struct{})

	switch ri.format {
	case conf.RecordFormatMPEGTS:
		ri.format2 = &formatMPEGTS{
			ri: ri,
		}
		ok := ri.format2.initialize()
		ri.skip = !ok

	default:
		ri.format2 = &formatFMP4{
			ri: ri,
		}
		ok := ri.format2.initialize()
		ri.skip = !ok
	}

	if !ri.skip {
		ri.stream.StartReader(ri)
	}

	ri.Log(logger.Debug, "new recorder Instance: %s", ri.pathName)
	ri.splitFlag = 0
	ri.splitStartTS = time.Now().UnixMilli()
	ri.lastVideoTS = time.Now()
	ri.lastAudioTS = time.Now()
	ri.recordFile = ""
	ri.game = ""
	ri.round = ""

	go ri.run()
}

func (ri *recorderInstance) close() {
	close(ri.terminate)
	<-ri.done

	ri.Log(logger.Debug, "close recorderInstance: %s", ri.savepath)
}

func (ri *recorderInstance) run() {
	defer close(ri.done)

	if !ri.skip {
		select {
		case err := <-ri.stream.ReaderError(ri):
			ri.Log(logger.Error, err.Error())

		case <-ri.terminate:
		}

		ri.stream.RemoveReader(ri)
	} else {
		<-ri.terminate
	}

	ri.format2.close()
}
