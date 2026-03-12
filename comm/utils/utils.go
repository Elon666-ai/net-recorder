package utils

import (
	"bufio"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	mathRand "math/rand"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
)

var runEnv string = "dev"

var lockSN = &sync.RWMutex{}
var mapStreamSN map[string]int32 = make(map[string]int32)

func GetRamSeqNum(sid string) int32 {
	lockSN.Lock()
	defer lockSN.Unlock()

	mapStreamSN[sid] += 1
	return mapStreamSN[sid]
}

func ResetRamSeqNum() {
	lockSN.Lock()
	defer lockSN.Unlock()

	for sid := range mapStreamSN {
		mapStreamSN[sid] = 0
	}
}

func GetSeqNum(sid string) int32 {
	sn := GetSN(sid)
	sn += 1
	SetSN(sid, sn)
	return int32(sn)
}

func ResetSeqNum(sid string) {
	SetSN(sid, 0)
}

func init() {

	//环境变量 > .env 文件
	env, _ := GetEnvFromFile(ENV_FILE, "ENV")
	if os.Getenv("ENV") != "" {
		env = os.Getenv("ENV")
	}

	env = strings.TrimRight(env, "\r\n")
	env = strings.TrimSpace(env)
	env = strings.ToLower(env)
	if env != "prod" && env != "stag" && env != "uat" && env != "dev" && env != "test" {
		env = ""
	}
	runEnv = env

	// os.MkdirAll("./logs", 0750)
	os.MkdirAll(RECORD_SYNC_PATH, 0750)
	// os.MkdirAll(SCREENSHOT_SAVE_PATH, 0750)
	os.MkdirAll(FILE_UPLOAD_DIR, 0750)
	os.MkdirAll(MP4_FIX_DIR, 0750)

	// now := time.Now()
	// str := RECORD_SAVE_PATH + "/" + now.Format("20060102")
	// os.MkdirAll(str, 0750)

	// os.Mkdir(str+"/snapshots", 0750)
	// os.Mkdir(str+"/gifs", 0750)

	go func() {
		ticker := time.NewTicker(CleanupInterval)
		for range ticker.C {
			rateLimitMap = sync.Map{}
		}
	}()
}

func CalcPageOffset(page string, pageSize string) (int64, int64) {
	n, _ := strconv.Atoi(page)
	if n == 0 {
		n = 1
	}

	size, _ := strconv.Atoi(pageSize)
	switch {
	case size > 100:
		size = 100
	case size <= 0:
		size = 20
	}

	offset := (n - 1) * size

	return int64(offset), int64(size)
}

func CreateIfNotExist(dir string) bool {

	_, err := os.Stat(dir)
	if err == nil {
		return true
	}

	err = os.MkdirAll(dir, 0750)
	//return os.IsExist(err) //it's a bug
	return err == nil
}

func CheckFileExist(filename string) bool {
	_, err := os.Open(filename)
	return err == nil
}

func GetLocalIp() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet == nil || ipNet.IP.IsLoopback() {
			continue
		}

		if ipNet.IP.To4() != nil { // IPv4
			return ipNet.IP.String()
		} else if len(ipNet.IP) > 15 && ipNet.IP[0] == 239 && ipNet.IP[1] == 255 { // IPv6 link-local unicast
			return fmt.Sprintf("fe80::%x", ipNet.IP[2:])
		}
	}

	return ""
}

func GetList(value string, sep string) []string {
	var res = []string{}

	myList := strings.Split(value, sep)
	for _, v := range myList {
		if v == "" {
			continue
		}
		res = append(res, v)
	}

	return res
}

func StrCmp(str1 string, str2 string) bool {
	if strings.EqualFold(str1, str2) {
		return true
	} else {
		return false
	}
}

func AppendResetLog() {
	f, err := os.OpenFile(RESET_LOGFILE, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0660)
	if err == nil {
		now := time.Now()
		log := fmt.Sprintf("%s %s restart at %s\n", APP_NAME, VERSION, now.Format("20060102150405"))
		f.WriteString(log)
		f.Close()
	}
}

func LogPid() {
	f, err := os.OpenFile(PID_LOGFILE, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0660)
	if err == nil {
		pid := syscall.Getpid()
		f.WriteString(fmt.Sprintf("%d", pid))
		f.Close()
	}
}

func GetPid() int {
	data, err := os.ReadFile(PID_LOGFILE)
	if err != nil {
		fmt.Println(PID_LOGFILE, "not found!")
		return 0
	}

	pid, _ := strconv.Atoi(string(data))
	return pid
}

func SetSN(sid string, sn int) {
	aSid := strings.Split(sid, "/")
	fn := sid
	if len(aSid) == 2 {
		fn = aSid[1]
	}
	snLogFile := fmt.Sprintf("%s-SN.txt", fn)
	f, err := os.OpenFile(snLogFile, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0660)
	if err == nil {
		f.WriteString(fmt.Sprintf("%d", sn))
		f.Close()
	}
}

func GetSN(sid string) int {
	aSid := strings.Split(sid, "/")
	fn := sid
	if len(aSid) == 2 {
		fn = aSid[1]
	}
	snLogFile := fmt.Sprintf("%s-SN.txt", fn)
	data, err := os.ReadFile(snLogFile)
	if err != nil {
		SetSN(sid, 0)
		return 0
	}

	sn, _ := strconv.Atoi(string(data))
	return sn
}

func GetUUID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		log.Fatal(err)
	}
	uuid := fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
	return uuid
}

func GetRandomResult() int {
	// rand.Seed(1) // 设置随机数种子，不设置的话，默认使用当前时间作为种子
	min, max := 0, 2
	k := mathRand.Intn(max-min+1) + min
	return k
}

// SCDMain/8100081_Main
func PickMcidFromSid(sid string) string {

	arr := strings.Split(sid, "/")
	if len(arr) == 2 {
		arr = strings.Split(arr[1], "_")
		if len(arr) == 2 {
			return arr[0]
		}
	}
	return ""
}

func GetAppStream(uri string) (string, string) {
	arr := strings.Split(uri, "/")
	if len(arr) == 5 {
		return arr[3], arr[4]
	}
	return "", ""
}

func IsMP4(filename string) bool {
	ext := filepath.Ext(filename)
	return strings.EqualFold(ext, ".mp4") // 忽略大小写比较
}

func IsFLV(filename string) bool {
	ext := filepath.Ext(filename)
	return strings.EqualFold(ext, ".flv") // 忽略大小写比较
}

func IsDirEmpty(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	return len(entries) == 0
}

func GetNewFilepath(oldFilepath, code string) string {
	dir := filepath.Dir(oldFilepath)
	ext := filepath.Ext(oldFilepath)
	filename := strings.TrimSuffix(filepath.Base(oldFilepath), ext)
	arr := strings.Split(filename, ".")
	newFilepath := dir + "/" + arr[0] + "-" + code + ext
	return newFilepath
}

func CopyFile(dst, src string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	// 将目标文件的内容写入磁盘
	return destFile.Sync()
}

func GetConfigFile() (string, string) {

	configFile := CONF_FILE
	if len(runEnv) > 0 {
		configFile = CONF_FILE + "." + runEnv
	}

	return configFile, runEnv
}

func GetRunEnv() string {
	return runEnv
}

// GetEnvFromFile 读取 .env 文件并返回指定 key 的值
func GetEnvFromFile(filename, key string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 跳过空行或注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, key+"=") {
			value := strings.TrimPrefix(line, key+"=")
			return value, nil
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", errors.New("key not found in file")
}

// ParseGOMemLimit 读取 GOMEMLIMIT 并转换为 int64 字节数
func ParseGOMemLimit() (int64, error) {
	val := os.Getenv("GOMEMLIMIT")
	if val == "" {
		return 0, nil // 未设置
	}

	return parseBytes(val)
}

// parseBytes 解析带单位的内存字符串 (兼容 Go 官方格式)
func parseBytes(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty string")
	}

	// 找到数字部分的结束位置
	end := 0
	for i, r := range s {
		if !unicode.IsDigit(r) {
			end = i
			break
		}
		end = i + 1
	}

	// 解析数字部分
	numStr := s[:end]
	val, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number: %v", err)
	}

	// 解析单位部分
	unit := s[end:]
	var multiplier int64 = 1

	switch unit {
	case "", "B":
		multiplier = 1
	case "KiB":
		multiplier = 1 << 10 // 1024
	case "MiB":
		multiplier = 1 << 20 // 1024 * 1024
	case "GiB":
		multiplier = 1 << 30 // 1024 * 1024 * 1024
	case "TiB":
		multiplier = 1 << 40
	case "KB", "k": // 十进制单位
		multiplier = 1000
	case "MB", "M":
		multiplier = 1000 * 1000
	case "GB", "G":
		multiplier = 1000 * 1000 * 1000
	case "TB", "T":
		multiplier = 1000 * 1000 * 1000 * 1000
	default:
		return 0, fmt.Errorf("unknown unit: %s", unit)
	}

	return val * multiplier, nil
}

func GetContainerMemoryLimit() (uint64, error) {
	// cgroup v2
	if data, err := os.ReadFile("/sys/fs/cgroup/memory.max"); err == nil {
		s := strings.TrimSpace(string(data))
		if s != "max" {
			if v, err := strconv.ParseUint(s, 10, 64); err == nil {
				return v, nil
			}
		}
	}

	// cgroup v1
	if data, err := os.ReadFile("/sys/fs/cgroup/memory/memory.limit_in_bytes"); err == nil {
		if v, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64); err == nil {
			// v1 unlimited 会返回一个非常大的数
			if v < 1<<60 {
				return v, nil
			}
		}
	}

	return 0, errors.New("cannot detect container memory limit")
}

func GetTableStreamView(uri string) (string, string, string) {
	arr := strings.Split(uri, "/")
	if len(arr) == 5 {
		arr2 := strings.Split(arr[4], "-")
		if len(arr2) == 2 {
			return arr2[0], arr[4], arr2[1]
		} else {
			return arr[4], arr[4], ""
		}
	}
	return "", "", ""
}
