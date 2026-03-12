package services

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"mediamtx/comm/models"
	"mediamtx/comm/tracer"
	"mediamtx/comm/utils"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func AwsMinioUpload(fPath, game, round string, dur int) {

	endpoint, accessKeyID, secretAccessKey, _ := models.GetAwsMinioConf()

	tr := &http.Transport{
		// WARNING: InsecureSkipVerify disables certificate verification.
		// This should only be used for development/testing with self-signed certificates.
		// For production, configure proper TLS certificates or use a proper CA-signed certificate.
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:     credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure:    true,
		Transport: tr,
	})
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "Failed to create-minio client: %v", err)
		MsgToNotifier(&models.StatRecordBody{
			GameTypeId: game,
			GameRound:  round,
			IsSucceed:  false,
			Reason:     fmt.Sprintf("Failed to create-minio client: %v", err),
		})
	}

	// stat file first to derive size/timeout
	fi, _ := os.Stat(fPath)
	sizeBytes := fi.Size()
	sizeMB := float64(sizeBytes) / (1024.0 * 1024.0)

	// derive timeout based on size (base 60s + 15s per 10MB)
	baseTimeout := 60 * time.Second
	additional := time.Duration(sizeBytes/(10*1024*1024)) * 15 * time.Second
	uploadTimeout := baseTimeout + additional
	if uploadTimeout < 30*time.Second {
		uploadTimeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), uploadTimeout)
	defer cancel()

	bucketName := utils.GetRunEnv()
	fileName := filepath.Base(fPath)
	contentType := "video/mp4"

	_, err = minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "BucketExists check failed: %v", err)
		// continue to attempt MakeBucket below
	}

	_, err = minioClient.FPutObject(ctx, bucketName, fileName, fPath,
		minio.PutObjectOptions{ContentType: contentType})
	if err == nil {
		tracer.LogDebug(tracer.ID_APP, "%s/%s aws-minio-write succeed! size=%.2f MB",
			bucketName, fileName, sizeMB)
		MsgToNotifier(&models.StatRecordBody{
			GameTypeId:     game,
			GameRound:      round,
			IsSucceed:      true,
			PlaybackUri:    fmt.Sprintf("https://minio-api.example.com/%s/%s", bucketName, fileName),
			RecordDuration: int64(dur),
		})
		return
	}

	tracer.LogWarn(tracer.ID_APP, "Failure: aws-minio-write %s/%s failed! will retry up to 10 times. err=%v",
		bucketName, fileName, err)

	// async retry with exponential backoff + jitter; use local copies to avoid closure issues
	go func(localClient *minio.Client, localBucket, localFile, localPath string, localSize float64) {
		var lastErr error
		maxRetries := 10
		for i := 0; i < maxRetries; i++ {
			// exponential backoff with cap and jitter
			base := time.Duration(1<<uint(i)) * time.Second // 1s,2s,4s...
			if base > 60*time.Second {
				base = 60 * time.Second
			}
			jitter := time.Duration((i*73)%500) * time.Millisecond // deterministic small jitter
			sleep := base + jitter
			time.Sleep(sleep)

			// increase timeout for retries (cap at 15min)
			retryTimeout := uploadTimeout + time.Duration(i)*30*time.Second
			if retryTimeout > 15*time.Minute {
				retryTimeout = 15 * time.Minute
			}
			retryCtx, cancelRetry := context.WithTimeout(context.Background(), retryTimeout)
			_, err := localClient.FPutObject(retryCtx, localBucket, localFile, localPath,
				minio.PutObjectOptions{ContentType: contentType})
			cancelRetry()
			if err == nil {
				tracer.LogDebug(tracer.ID_APP, "[retry:%d] aws-minio-write %s/%s succeed! size=%.2f MB",
					i, localBucket, localFile, localSize)
				MsgToNotifier(&models.StatRecordBody{
					GameTypeId:     game,
					GameRound:      round,
					IsSucceed:      true,
					PlaybackUri:    fmt.Sprintf("https://minio-api.example.com/%s/%s", bucketName, fileName),
					RecordDuration: int64(dur),
				})

				return
			}
			lastErr = err
			tracer.LogWarn(tracer.ID_APP, "[retry:%d] aws-minio-write %s/%s failed: %v", i, localBucket, localFile, err)
		}
		tracer.LogWarn(tracer.ID_APP, "Failure: aws-minio-write %s/%s[%.2f MB] failed after retry 10 times!",
			localBucket, localFile, localSize)
		MsgToNotifier(&models.StatRecordBody{
			GameTypeId: game,
			GameRound:  round,
			IsSucceed:  false,
			Reason: fmt.Sprintf("Failure: aws-minio-write %s/%s[%.2f MB] failed after 10 retries. %v",
				localBucket, localFile, localSize, lastErr),
		})

		// go SendMsgToLark(fmt.Sprintf("Failure: aws-minio-write %s/%s[%.2f MB] failed after retries: %v",	localBucket, localFile, localSize, lastErr))
		// wait sync to upload next time.
		os.Rename(fPath, path.Join(utils.RECORD_SYNC_PATH, filepath.Base(fPath)))
		tracer.LogDebug(tracer.ID_APP, "Rename %s ---> %s", fPath, path.Join(utils.RECORD_SYNC_PATH, filepath.Base(fPath)))
	}(minioClient, bucketName, fileName, fPath, sizeMB)
}

func AwsMinioSync() {
	ctx := context.Background()
	endpoint, accessKey, secretKey, _ := models.GetAwsMinioConf()
	bucketName := utils.GetRunEnv()

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: true,
	})
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "Failed to create minio client: %v", err)
		return
	}

	// 获取远端对象清单
	remoteObjects := map[string]minio.ObjectInfo{}
	for obj := range client.ListObjects(ctx, bucketName, minio.ListObjectsOptions{Recursive: true}) {
		if obj.Err != nil {
			continue
		}
		remoteObjects[obj.Key] = obj
	}
	localDir := utils.RECORD_SYNC_PATH

	// 遍历本地文件
	filepath.Walk(localDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		key := filepath.Base(path)
		//remote, exists := remoteObjects[key]

		// 判断是否需要上传. 未知原因导致一些遗漏录像文件未上传成功，改为全部sync上传。成功后删除本地文件。
		//if !exists || info.ModTime().After(remote.LastModified) || info.Size() != remote.Size
		{
			log.Printf("minio syncing %s ...", key)
			_, err := client.FPutObject(ctx, bucketName, key, path, minio.PutObjectOptions{
				ContentType: "video/mp4",
			})
			if err != nil {
				log.Printf("minio sync failed %s: %v", key, err)
				return nil
			}
			log.Printf("✅ minio sync: %s/%s (%.2f MB) done.", bucketName, key, float64(info.Size())/(1024*1024))
			os.Remove(key)
		}
		return nil
	})
}

func AwsS3Upload(fPath, game, round string, dur int) {
	dstPath := path.Join(utils.GetRunEnv(), filepath.Base(fPath))
	bucketAddr := models.GetBucketAddr()
	target := bucketAddr + "/" + dstPath
	size := 0.0
	fInfo, statErr := os.Stat(fPath)
	if statErr == nil {
		size = float64(fInfo.Size()) / (1024 * 1024)
	}
	cmd := exec.Command("aws", "s3", "cp", fPath, target, "--content-type", "video/mp4")
	out, err := cmd.CombinedOutput()
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "Failure: aws-s3-write %s failed! err=%v, output=%s", dstPath, err, string(out))
		go func() {
			for i := 0; i < 10; i++ {
				time.Sleep(time.Second * time.Duration(i<<2))
				out, err = cmd.CombinedOutput()
				if err == nil {
					tracer.LogDebug(tracer.ID_APP, "[retry:%d]aws-s3-write %s succeed!", i, dstPath)
					MsgToNotifier(&models.StatRecordBody{
						GameTypeId:     game,
						GameRound:      round,
						IsSucceed:      true,
						PlaybackUri:    fmt.Sprintf("https://12345678.cloudfront.net/%s", target),
						RecordDuration: int64(dur),
					})

					return
				}
			}
			tracer.LogWarn(tracer.ID_APP, "Failure: aws-s3-write %s[%.2f MB] failed!%v", dstPath, size, err)
			MsgToNotifier(&models.StatRecordBody{
				GameTypeId: game,
				GameRound:  round,
				IsSucceed:  false,
				Reason:     fmt.Sprintf("Failure: aws-s3-write %s[%.2f MB] failed!%v", dstPath, size, err),
			})

			//go SendMsgToLark(fmt.Sprintf("Failure: aws-s3-write %s[%.2f MB] failed!%v", dstPath, size, err))
			// wait sync to upload next time.
			os.Rename(fPath, path.Join(utils.RECORD_SYNC_PATH, filepath.Base(fPath)))
		}()
		return
	}

	tracer.LogDebug(tracer.ID_APP, "aws-s3-write %s succeed! size=%.2f MB", dstPath, size)
	MsgToNotifier(&models.StatRecordBody{
		GameTypeId:     game,
		GameRound:      round,
		IsSucceed:      true,
		PlaybackUri:    fmt.Sprintf("https://12345678.cloudfront.net/%s", dstPath),
		RecordDuration: int64(dur),
	})
}

func AwsS3Sync() {
	localDir := utils.RECORD_SYNC_PATH
	c := exec.Command("aws", "s3", "sync", localDir, models.GetBucketAddr()+"/"+utils.GetRunEnv())
	_, err := c.CombinedOutput()
	if err != nil {
		tracer.LogWarn(tracer.ID_APP, "s3-sync failure! err=%v", err)
	} else {
		tracer.LogInfo(tracer.ID_APP, "s3-sync succeed!")
	}
}
