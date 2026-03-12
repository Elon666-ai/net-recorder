package apis

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"mediamtx/comm/models"
	"mediamtx/comm/services"
	"mediamtx/comm/tasks"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
	"mediamtx/internal/recorder"

	"github.com/gin-gonic/gin"
)

func sendResponse(c *gin.Context, code int, codeMsg string, data interface{}) {
	c.JSON(code, models.HttpRespMsg{
		Code: code,
		Msg:  codeMsg,
		Data: data,
	})

	tracer.LogDebug(tracer.ID_APP, "httpcode=%d, %s", code, codeMsg)
}

func ApiPostRecordSplit(c *gin.Context) {
	body := &models.ApiRecordSplit{}
	err := c.ShouldBindJSON(body)
	if err != nil {
		sendResponse(c, http.StatusBadRequest, "invalid request: "+err.Error(), "")
		return
	}

	token := c.GetHeader("Authorization")
	if len(body.Time) == 0 || len(token) == 0 || len(body.Table) == 0 {
		sendResponse(c, http.StatusBadRequest, "missing parameters.", "")
		return
	}

	md5String := fmt.Sprintf("%s%s%s", utils.APP_NAME, body.Time, body.Table)
	if len(body.Round) > 1 {
		md5String += body.Round
	}
	if len(body.Game) > 1 {
		md5String += body.Game
	}
	md5Hex := services.MD5Sum(md5String)
	if md5Hex != token {
		sendResponse(c, http.StatusUnauthorized, "invalid token!", "")
		return
	}

	expTS, err := strconv.Atoi(body.Time)
	tsNow := time.Now().Unix()
	if err != nil || tsNow > int64(expTS) {
		sendResponse(c, http.StatusUnauthorized, "token expired!", "")
		return
	}

	table := body.Table
	gc := body.Round
	game := body.Game

	if len(game) == 0 {
		if len(gc) == 0 {
			if models.GetNotAlwaysRecord() {
				tasks.StartGameStream(table, "live", gc)
			} else {
				for _, sid := range models.GetSidList(table) {
					tracer.LogDebug(tracer.ID_APP, "start-rec, restart ingesting %s", sid)
					tasks.RestartIngestApi(sid)
				}
			}
		} else {
			recorder.MsgToRecorder(table, game, gc, gc)
			if models.GetNotAlwaysRecord() {
				go tasks.StopGameStream(table, game, gc)
			}
		}
	} else {
		if len(gc) == 0 {
			tasks.StartGameStream(table, game, gc)
		} else {
			recorder.MsgToRecorder(table, game, gc, gc+"-"+game)
			go tasks.StopGameStream(table, game, gc)
		}
	}

	sendResponse(c, http.StatusOK, http.StatusText(http.StatusOK), nil)
	tracer.LogDebug(tracer.ID_APP, "api:split-rec(table=%s,game=%s,round=%s)", body.Table, body.Game, body.Round)
}
