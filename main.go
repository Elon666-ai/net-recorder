// main executable.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"runtime/debug"

	"syscall"

	"mediamtx/comm/apis"
	"mediamtx/comm/models"
	"mediamtx/comm/services"
	"mediamtx/comm/tasks"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
	"mediamtx/internal/core"

	_ "go.uber.org/automaxprocs"
)

var BuildTime string

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "-V" || os.Args[1] == "-v") {
		fmt.Println(utils.APP_NAME, utils.VERSION, "BuildTime:", BuildTime, utils.GetVersionModification())
		return
	}

	var confFile string = utils.CONF_FILE_STREAMER
	if len(os.Args) >= 2 {
		confFile = os.Args[1]
	}

	if !utils.CheckFileExist(confFile) {
		fmt.Println(confFile, " not found! exit!")
		os.Exit(1)
	}

	defer tracer.TryException()
	utils.AppendResetLog()

	/*
		在 Kubernetes (Docker/Containerd) 环境中，默认情况下，容器内的进程看到的 /proc 文件系统（包含 CPU 和内存信息）是宿主机（Node） 的信息，而不是 Cgroup 限制后的资源配额。
	*/
	strBuildInfo := utils.APP_NAME + " " + utils.VERSION + ",BuildTime:" + BuildTime
	numCPU := runtime.GOMAXPROCS(0)
	capacity, err := utils.GetContainerMemoryLimit()
	if err != nil {
		capacity = ((2 << 10) << 10) << 10
	}
	fmt.Printf("container memory capacity: %d bytes\n", capacity)
	debug.SetMemoryLimit(int64(capacity * 75 / 100))
	debug.SetGCPercent(200)

	tracer.LogInfo(tracer.ID_APP, "start mediamtx streaming server.")
	args := []string{confFile}
	s, ok := core.New(args)
	if !ok {
		os.Exit(2)
	}

	confFile, env := utils.GetConfigFile()
	tracer.LogInfo(tracer.ID_APP, "env=%s, config=%s\n", env, confFile)
	if !utils.CheckFileExist(confFile) {
		tracer.LogWarn(tracer.ID_APP, "%s not found!", confFile)
		s.Wait()
		os.Exit(3)
	}
	conf, err := models.ConfLoad(confFile)
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "load %s failure! err=%v", confFile, err)
		s.Wait()
		os.Exit(4)
	}

	strBuildInfo += fmt.Sprintf(",cpunum=%d,memory=%dGB", numCPU, capacity/1024/1024/1024)
	tracer.LogInfo(tracer.ID_APP, "%v, env:%s", strBuildInfo, env)

	if len(conf.RedisServer.Host) > 1 && conf.RedisServer.Port > 1000 {
		tracer.LogInfo(tracer.ID_APP, "Init redis as cache-queue")
		utils.InitCache(conf.RedisServer.Host, conf.RedisServer.Port, conf.RedisServer.Password, conf.RedisServer.Db, true)
		defer utils.CloseCache()
	}

	if len(conf.InputStreamList) > 0 {
		tracer.LogInfo(tracer.ID_APP, "start IngestMainThread(pull stream from CDN and push to recorder).")
		go tasks.IngestMainThread(conf.InputStreamList)
	}

	if models.CheckIfAwsMinioConfigured() {
		tracer.LogInfo(tracer.ID_APP, "start UploaderMainThread. aws-net-storage sdk: %s", conf.AwsMinio.Endpoint)
	} else {
		tracer.LogInfo(tracer.ID_APP, "start UploaderMainThread. aws-net-storage sdk: %s", conf.Storage.OutputBucket)
		ret := utils.CreateAwsCredential()
		if ret < 0 {
			tracer.LogWarn(tracer.ID_APP, "generate aws credentials failure! errCode=%d", ret)
		} else if ret == 0 {
			tracer.LogInfo(tracer.ID_APP, "skip to generate aws credentials!")
		} else {
			tracer.LogInfo(tracer.ID_APP, "generate aws credentials success!")
		}
	}
	go tasks.UploaderMainThread(utils.RECORD_SAVE_PATH)

	if conf.HttpPort > 1000 {
		go func() {
			defer tracer.TryException()

			r := apis.NewRouter()
			tracer.LogInfo(tracer.ID_APP, "restApiSvr listening on http::%d", conf.HttpPort)
			r.Run(fmt.Sprintf(":%d", conf.HttpPort))
		}()
	}

	if conf.HttpsPort > 1000 {
		go func() {
			defer tracer.TryException()

			r := apis.NewRouter()
			_, err1 := os.Stat(conf.HttpsCrtFile)
			_, err2 := os.Stat(conf.HttpsKeyFile)
			if err1 == nil && err2 == nil {
				tracer.LogInfo(tracer.ID_APP, "restApiSvr listening on https::%d", conf.HttpsPort)
				r.RunTLS(fmt.Sprintf(":%d", conf.HttpsPort), conf.HttpsCrtFile, conf.HttpsKeyFile)
			} else {
				tracer.LogWarn(tracer.ID_APP, "%v,%v", err1, err2)
			}
		}()
	}

	go tasks.MonitorMainThread()
	go services.NotifierMainThread()

	utils.LogPid()

	if len(conf.InputStreamList) > 0 {
		tasks.IngestorWaitGroup.Add(1)
	}
	tasks.MonitorWaitGroup.Add(1)
	tasks.UploaderWaitGroup.Add(1)

	defer func() {
		s.Close()

		tasks.UploaderWaitGroup.Wait()
		if len(conf.InputStreamList) > 0 {
			tasks.IngestorWaitGroup.Wait()
		}
		tasks.MonitorWaitGroup.Wait()

		// Kill ffmpeg and ffprobe processes
		if runtime.GOOS == "windows" {
			// Windows: use taskkill
			exec.Command("taskkill", "/F", "/IM", "ffmpeg.exe").Run()
			exec.Command("taskkill", "/F", "/IM", "ffprobe.exe").Run()
		} else {
			// Unix/Linux: use pkill
			exec.Command("pkill", "-9", "ffmpeg").Run()
			exec.Command("pkill", "-9", "ffprobe").Run()
		}
		tracer.LogWarn(tracer.ID_APP, "Exit main process!")
	}()

	tracer.LogInfo(tracer.ID_APP, "enter mainThread env=%s, config=%s", env, confFile)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	<-quit
}
