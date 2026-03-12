package models

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type MqttConfig struct {
	BrokerAddr string
	User       string
	Password   string
}
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	Db       int
}
type WsConfig struct {
	HttpPort  int
	HttpsPort int
}
type LarkConfig struct {
	LarkWebhook string
	LarkSecret  string
}
type AwsMinioConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Domain    string
}

type TcpSockConfig struct {
	Debug            bool   // 是否Debug模式
	Host             string // 当前服务主机IP
	TcpPort          int    // 当前服务端口
	Name             string // 当前服务名称
	Version          string // 当前服务版本号
	MaxPackSize      uint32 // 传输数据包最大值
	MaxConn          int    // 当前服务允许的最大连接数
	WorkerPoolSize   uint32 // work池大小
	WorkerTaskMaxLen uint32 // work对应的执行队列内任务数量的上限
	MaxMsgChanLen    int    // 读写消息的通道最大缓冲数
}
type OutputStreamConfig struct {
	RtmpServer string
}
type NetStorageConfig struct {
	OutputBucket string
}

// Env: DEV/TEST/UAT/STAG/PROD
type CommConfig struct {
	HttpPort        int
	HttpsPort       int
	HttpsCrtFile    string
	HttpsKeyFile    string
	RedisServer     RedisConfig
	WsServer        WsConfig
	TcpSockSvr      TcpSockConfig
	InputStreamList []string
	OutputStreamer  OutputStreamConfig
	Storage         NetStorageConfig
	SrsHttpApi      string
	NotAlwaysRecord bool
	LarkApi         LarkConfig
	AwsMinio        AwsMinioConfig
	StatApiAddr     string
	StatApiSecret   string
}

var commSetting = &CommConfig{}

func ConfLoad(filename string) (*CommConfig, error) {

	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, commSetting)
	if err != nil {
		return nil, err
	}

	aesKey := os.Getenv("BOOTSTRAP_JASYPT_ENCRYPTOR_PASSWORD")
	if len(aesKey) > 0 {
		config, err := NacosFetchConfig2(aesKey)
		if err != nil {
			fmt.Printf("nacos fetch config failure: %v\n", err)
		} else {
			fmt.Println("nacos fetch config success! ")
			commSetting.InputStreamList = strings.Split(config.InputStreamList, ",")
			fmt.Println("nacos InputStreamList:", commSetting.InputStreamList)
		}
	} else {
		fmt.Println("no BOOTSTRAP_JASYPT_ENCRYPTOR_PASSWORD found, skip nacos config fetch")
	}

	val := os.Getenv("MINIO_EP")
	if val != "" {
		commSetting.AwsMinio.Endpoint = val
	}
	val = os.Getenv("MINIO_AK")
	if val != "" {
		commSetting.AwsMinio.AccessKey = val
	}
	val = os.Getenv("MINIO_SK")
	if val != "" {
		commSetting.AwsMinio.SecretKey = val
	}
	val = os.Getenv("MINIO_URL")
	if val != "" {
		commSetting.AwsMinio.Domain = val
	}
	apiAddr := os.Getenv("STATAPI_ADDR")
	if len(apiAddr) > 1 {
		commSetting.StatApiAddr = apiAddr
	}
	apiSecret := os.Getenv("STATAPI_SECRET")
	if len(apiSecret) > 1 {
		commSetting.StatApiSecret = apiSecret
	}

	return commSetting, nil
}

func GetBucketAddr() string {
	return commSetting.Storage.OutputBucket
}
func GetS3Bucket() string {
	return strings.TrimPrefix(commSetting.Storage.OutputBucket, "s3://")
}

//	func GetBucketPath() string {
//		var bucketPath string = "common-live-test"
//		switch commSetting.Env {
//		case "test":
//			bucketPath = "common-live-test"
//		case "uat":
//			bucketPath = "common-live-uat"
//		case "stag":
//			bucketPath = "common-live-staging"
//		case "prod":
//			bucketPath = "common-live-prod"
//		}
//		return bucketPath
//	}
func GetOutputRtmpServer() string {
	return commSetting.OutputStreamer.RtmpServer
}
func GetSrsHttpApi() string {
	return commSetting.SrsHttpApi
}
func GetNotAlwaysRecord() bool {
	return commSetting.NotAlwaysRecord
}
func GetTcpMaxMsgChanLen() int {
	return commSetting.TcpSockSvr.MaxMsgChanLen
}
func GetTcpWorkerPoolSize() uint32 {
	return commSetting.TcpSockSvr.WorkerPoolSize
}
func GetTcpMaxPackSize() uint32 {
	return commSetting.TcpSockSvr.MaxPackSize
}
func GetTcpWorkerTaskMaxLen() uint32 {
	return commSetting.TcpSockSvr.WorkerTaskMaxLen
}
func GetTcpName() string {
	return commSetting.TcpSockSvr.Name
}
func GetTcpHost() string {
	return commSetting.TcpSockSvr.Host
}
func GetTcpPort() int {
	return commSetting.TcpSockSvr.TcpPort
}
func GetTcpMaxConn() int {
	return commSetting.TcpSockSvr.MaxConn
}

func GetLarkWebhook() string {
	return commSetting.LarkApi.LarkWebhook
}
func GetLarkSecret() string {
	return commSetting.LarkApi.LarkSecret
}
func GetAwsMinioConf() (string, string, string, string) {
	return commSetting.AwsMinio.Endpoint, commSetting.AwsMinio.AccessKey, commSetting.AwsMinio.SecretKey, commSetting.AwsMinio.Domain
}
func CheckIfAwsMinioConfigured() bool {
	if commSetting.AwsMinio.Endpoint != "" && commSetting.AwsMinio.AccessKey != "" && commSetting.AwsMinio.SecretKey != "" {
		return true
	}
	return false
}
func GetStatApiConf() (string, string) {
	return commSetting.StatApiAddr, commSetting.StatApiSecret
}
