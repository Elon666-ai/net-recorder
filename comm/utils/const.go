package utils

const (
	APP_NAME = "net-recorder"
	VERSION  = "v1.0.0"
)

var versionModification = map[string]string{
	"v1.0.0": `init release`,
}

func GetVersionModification() string {
	return versionModification[VERSION]
}

const (
	TX_KEY_MAIN       = "4y6CwmJFRDcAHyXGDr"
	TX_KEY_BACK       = "wGcXBm26z8ZeiGTb76"
	TX_TOKEN_DURATION = 86400
)

const (
	SUCCESS = 0
	ERROR   = -1

	ERR_UNKNOWN_MSG   = -1001
	ERR_INVALID_PARAM = -1002
	ERR_NO_PERMISSION = -1003
)

var MsgFlags = map[int]string{
	SUCCESS:           "success",
	ERROR:             "failure",
	ERR_UNKNOWN_MSG:   "unknown message",
	ERR_INVALID_PARAM: "invalid parameter",
	ERR_NO_PERMISSION: "no permission",
}

func GetMsg(code int) string {
	msg, ok := MsgFlags[code]
	if ok {
		return msg
	}

	return MsgFlags[ERROR]
}

const (
	CHAN_MSG_DEPTH = 800
)

const (
	ENV_FILE               = ".env"
	CONF_FILE_STREAMER     = "conf/mediamtx.yml"
	CONF_FILE              = "conf/recorder.json"
	RECORD_SAVE_PATH       = "./storage"
	SRS_RECORD_SAVE_PATH   = "./nginx/html"
	RECORD_SYNC_PATH       = SRS_RECORD_SAVE_PATH + "/sync"
	FILE_UPLOAD_DIR        = "./runs/upload_tmp"
	SCREENSHOT_SAVE_PATH   = "./screenshots"
	SRS_FILE_UPLOAD_DIR    = "./nginx/html/recordings"
	MP4_FIX_DIR            = FILE_UPLOAD_DIR + "/mp4fix"
	RESET_LOGFILE          = "./resetlog.txt"
	PID_LOGFILE            = "./pid.txt"
	BUCKET_PATH_RECORD     = "/recordings/"
	BUCKET_PATH_SCREENSHOT = "/screenshots/"
	BUCKET_PATH_BANNER     = "/banners/"
)

const (
	S3_SYNC_PICTURES          = "sync-pics"
	S3_UPLOAD_RECORD_FILE     = "upload-rec"
	S3_UPLOAD_SNAPSHOT_FILE   = "upload-file"
	S3_UPLOAD_SCREENSHOT_FILE = "upload-face"

	S3_UPLOAD_RESULT = "upload-result"
)

const (
	ACT_RESTART_INGEST     = "restart-ingest-pipe"
	ACT_RESTART_ALL_INGEST = "restart-all-ingest-pipe"
)
