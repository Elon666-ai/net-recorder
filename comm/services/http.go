package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mediamtx/comm/models"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
	"net/http"
	"time"
)

var ChanNotifier chan *models.StatRecordBody

func MsgToNotifier(msg *models.StatRecordBody) {
	// 非阻塞发送：通道满则丢弃并记录日志
	select {
	case ChanNotifier <- msg:
		// tracer.LogDebug(tracer.ID_APP, "send msg to ChanNotifier. %+v", msg)
		// ok
	default:
		tracer.LogWarn(tracer.ID_APP, "ChanNotifier full, drop msg: %s", msg.GameRound)
	}
}

func NotifierMainThread() {
	defer tracer.TryException()

	api, _ := models.GetStatApiConf()
	tracer.LogInfo(tracer.ID_APP, "ChanNotifier[%d] apiAddr= %s", utils.CHAN_MSG_DEPTH, api)
	ChanNotifier = make(chan *models.StatRecordBody, utils.CHAN_MSG_DEPTH)
	for {
		msg, ok := <-ChanNotifier
		if !ok {
			continue
		}
		tracer.LogDebug(tracer.ID_APP, "ChanNotifier recv msg: %+v", msg)
		go SubmitStatApi(msg)
	}
}

func SubmitStatApi(msg *models.StatRecordBody) error {
	var body []byte
	var err error

	transport := &http.Transport{
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 200,
		IdleConnTimeout:     90 * time.Second,
	}
	client := &http.Client{
		Timeout:   5 * time.Second,
		Transport: transport,
	}

	api, secret := models.GetStatApiConf()
	body, _ = json.Marshal(msg)
	req, err := http.NewRequest("POST", api, bytes.NewBuffer(body))
	if err != nil {
		fmt.Println(err)
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+secret)

	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start)
	defer resp.Body.Close()
	tracer.LogDebug(tracer.ID_APP, "POST %s done. elapsed=%v, err=%v, msg=%+v", api, elapsed, err, msg)
	return err
}
