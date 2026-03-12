package models

import (
	"mediamtx/comm/utils"
	"sync"
)

type HttpRespMsg struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

var mapGameStreamUri map[string]string = make(map[string]string)
var mapGameStreamSid map[string]string = make(map[string]string)
var lockGameStream = &sync.RWMutex{}

func GetGameUriList(table, game string) []string {
	lockGameStream.RLock()
	defer lockGameStream.RUnlock()

	return utils.GetList(mapGameStreamUri[table+game], ",")
}
func GetGameSidList(table, game string) []string {
	lockGameStream.RLock()
	defer lockGameStream.RUnlock()

	return utils.GetList(mapGameStreamSid[table+game], ",")
}
func SetGameIngestInfo(table, game string, uri, sid, view string) {
	lockGameStream.Lock()
	defer lockGameStream.Unlock()

	mapGameStreamUri[table+game] += uri + ","
	mapGameStreamSid[table+game] += sid + ","
	mapShmIdView[sid] = view
}
func ClrGameIngestInfo(table, game string) {
	lockGameStream.Lock()
	defer lockGameStream.Unlock()

	mapGameStreamUri[table+game] = ""
	mapGameStreamSid[table+game] = ""
}

// shmId equal to sid
var mapShmId map[string]string = make(map[string]string)
var mapShmIdView map[string]string = make(map[string]string)
var mapShmIdUri map[string]string = make(map[string]string)
var shmLock = &sync.RWMutex{}

// one table has more than one views.
func GetSidList(table string) []string {
	shmLock.RLock()
	defer shmLock.RUnlock()

	return utils.GetList(mapShmId[table], ",")
}
func GetUriList(table string) []string {
	shmLock.RLock()
	defer shmLock.RUnlock()

	return utils.GetList(mapShmIdUri[table], ",")
}
func GetSidView(shmId string) string {
	shmLock.RLock()
	defer shmLock.RUnlock()

	return mapShmIdView[shmId]
}
func SetIngestInfo(table string, uri, shmId, view string) {
	shmLock.Lock()
	defer shmLock.Unlock()

	mapShmId[table] += shmId + ","
	mapShmIdView[shmId] = view
	mapShmIdUri[table] += uri + ","
}

var mapStreamState map[string]int = make(map[string]int)
var stateLock = &sync.RWMutex{}

func SetStreamState(sid string, state int) {
	stateLock.Lock()
	defer stateLock.Unlock()

	mapStreamState[sid] = state
}
func GetStreamState(sid string) int {
	stateLock.RLock()
	defer stateLock.RUnlock()

	return mapStreamState[sid]
}

func GetOnlineSids() []string {
	stateLock.Lock()
	defer stateLock.Unlock()

	var streams []string
	for sid := range mapStreamState {
		if mapStreamState[sid] == 1 {
			streams = append(streams, sid)
		}
	}
	return streams
}
