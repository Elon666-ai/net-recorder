package recorder

import (
	"time"

	"mediamtx/comm/tracer"

	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4"
)

const (
	// this corresponds to concatenationTolerance
	maxBasetime = 1 * time.Second
)

// start next segment from the oldest next sample, in order to avoid negative basetimes (impossible) in fMP4.
// keep starting position within a certain distance from the newest next sample to avoid big basetimes.
func nextSegmentStartingPos(tracks []*formatFMP4Track) (time.Time, time.Duration) {
	var maxDTS time.Duration
	for _, track := range tracks {
		if track.nextSample != nil {
			dts := timestampToDuration(track.nextSample.dts, int(track.initTrack.TimeScale))
			if dts > maxDTS {
				maxDTS = dts
			}
		}
	}

	var oldestNTP time.Time
	oldestDTS := maxDTS

	for _, track := range tracks {
		if track.nextSample != nil {
			dts := timestampToDuration(track.nextSample.dts, int(track.initTrack.TimeScale))
			if (maxDTS-dts) <= maxBasetime && (dts <= oldestDTS) {
				oldestNTP = track.nextSample.ntp
				oldestDTS = dts
			}
		}
	}

	return oldestNTP, oldestDTS
}

type formatFMP4Track struct {
	f         *formatFMP4
	initTrack *fmp4.InitTrack

	nextSample *sample
}

func (t *formatFMP4Track) write(sample *sample) error {
	var err error = nil
	// wait the first video sample before setting hasVideo
	if t.initTrack.Codec.IsVideo() {
		t.f.hasVideo = true
	}

	sample, t.nextSample = t.nextSample, sample
	if sample == nil {
		return nil
	}
	sample.Duration = uint32(t.nextSample.dts - sample.dts)

	dts := timestampToDuration(sample.dts, int(t.initTrack.TimeScale))
	if t.f.currentSegment == nil {
		t.f.currentSegment = &formatFMP4Segment{
			f:        t.f,
			startDTS: dts,
			startNTP: sample.ntp,
		}
		t.f.currentSegment.initialize()
	}

	// 90000 = 1 秒(90kHz 时钟)
	if (dts - t.f.currentSegment.startDTS) < 0 {
		dts = t.f.currentSegment.startDTS // 对齐到 segment 起点
	}

	err = t.f.currentSegment.write(t, sample, dts)
	if err != nil {
		tracer.LogDebug(tracer.ID_APP, "packet write failure!")
		t.f.currentSegment.close(time.Now().Format("20060102150405"), false)
		oldestNTP, oldestDTS := nextSegmentStartingPos(t.f.tracks)
		t.f.currentSegment = &formatFMP4Segment{
			f:        t.f,
			startDTS: oldestDTS,
			startNTP: oldestNTP,
		}
		t.f.currentSegment.initialize()
		return err
	}

	if t.initTrack.Codec.IsVideo() {
		t.f.ri.lastVideoTS = time.Now()
	} else {
		t.f.ri.lastAudioTS = time.Now()
	}

	nextDTS := timestampToDuration(t.nextSample.dts, int(t.initTrack.TimeScale))

	if !t.nextSample.IsNonSyncSample &&
		((nextDTS-t.f.currentSegment.startDTS) >= t.f.ri.segmentDuration || t.f.ri.splitFlag == 1) {

		var code string = time.Now().Format("20060102150405")
		var doUpload bool = false
		// var dur int = int(time.Now().UnixMilli() - t.f.ri.splitStartTS)
		if t.f.ri.splitFlag == 1 {
			if len(t.f.ri.round) > 1 {
				code = t.f.ri.recordFile
				// if dur < 5000 {
				// 	// tracer.LogDebug(tracer.ID_APP, "code=%s, dur=%d ms. recording is too short to save.", code, dur)
				// 	return nil
				// }
				doUpload = true
			}
		} else {
			tracer.LogDebug(tracer.ID_APP, "split-record. %d >= %d", nextDTS, t.f.ri.segmentDuration)
			code += "-30m"
			doUpload = false
		}

		t.f.currentSegment.close(code, doUpload)
		oldestNTP, oldestDTS := nextSegmentStartingPos(t.f.tracks)
		t.f.currentSegment = &formatFMP4Segment{
			f:        t.f,
			startDTS: oldestDTS,
			startNTP: oldestNTP,
		}
		t.f.currentSegment.initialize()

		t.f.ri.splitStartTS = time.Now().UnixMilli()
		t.f.ri.splitFlag = 0
		t.f.ri.recordFile = ""
	}

	return nil
}
