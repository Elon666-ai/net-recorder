package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mediamtx/comm/models"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
	"net/http"
	"time"
)

type LarkMsg struct {
	Timestamp int64  `json:"timestamp"`
	Sign      string `json:"sign"`
	MsgType   string `json:"msg_type"`
	Content   struct {
		Text string `json:"text"`
	} `json:"content"`
}

func SendMsgToLark(text string) error {
	defer tracer.TryException()

	api := models.GetLarkWebhook()
	secret := models.GetLarkSecret()

	myText := utils.GetRunEnv() + ":" + time.Now().Format("20060102-150405") + ":" + text
	tracer.LogWarn(tracer.ID_APP, "%s", myText)

	if len(api) == 0 || len(secret) == 0 {
		return nil
	}

	timestamp := time.Now().Unix()
	sign, err := _GenSign(secret, timestamp)
	if err != nil {
		return err
	}

	content := struct {
		Text string "json:\"text\""
	}{
		Text: myText,
	}
	data := LarkMsg{
		Timestamp: timestamp,
		Sign:      sign,
		MsgType:   "text",
		Content:   content,
	}

	byteArray, err := json.Marshal(data)
	if err == nil {
		req, err := http.NewRequest("POST", api, bytes.NewBuffer(byteArray))
		if err == nil && req != nil {
			req.Header.Set("X-Custom-Header", "myvalue")
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{}
			resp, err := client.Do(req)
			if err == nil && resp.Body != nil {
				resp.Body.Close()
			}
		}
	}

	return err
}

func _GenSign(secret string, timestamp int64) (string, error) {
	//timestamp + key 做sha256, 再进行base64 encode
	stringToSign := fmt.Sprintf("%v", timestamp) + "\n" + secret
	var data []byte
	h := hmac.New(sha256.New, []byte(stringToSign))
	_, err := h.Write(data)
	if err != nil {
		return "", err
	}
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	return signature, nil
}
