package models

type ApiRecordSplit struct {
	Time  string `json:"time"`
	Table string `json:"table"`
	Round string `json:"round"`
	Game  string `json:"game"`
}

type StatRecordBody struct {
	GameTypeId     string `json:"gameTypeId"`
	GameRound      string `json:"gameRound"`
	IsSucceed      bool   `json:"isSucceed"`
	Reason         string `json:"reason"`
	PlaybackUri    string `json:"playbackUri"`
	RecordDuration int64  `json:"recordDuration"` // 秒
}
