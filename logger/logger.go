package logger

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

// 顏色代碼
const (
	ColorReset  = "\033[0m"
	ColorGray   = "\033[90m" // DEBUG
	ColorGreen  = "\033[92m" // INFO - 萊姆綠
	ColorYellow = "\033[93m" // WARN
	ColorRed    = "\033[91m" // ERROR
	ColorWhite  = "\033[97m" // 時間戳和消息
)

// 輪轉設置
const (
	MaxFileSize = 10 * 1024 * 1024 // 10MB
	LogFileName = "redis.log"
)

// Logger 結構體
type Logger struct {
	level       Level
	file        *os.File
	mutex       sync.Mutex // 保證線程安全
	currentDate string     // 當前日期，用於檢測日期變化
}

// 全局 logger 實例
var defaultLogger *Logger

// 初始化
func init() {
	defaultLogger = &Logger{
		level: INFO,
	}
	defaultLogger.initLogFile()
}

/*
 * 初始化logger
 */
func (l *Logger) initLogFile() {
	// 確保只有一個logger產生
	l.mutex.Lock()

	//釋放資源
	defer l.mutex.Unlock()

	// 1. 獲取當前日期
	now := time.Now()
	currentDate := now.Format("20060102")

	// 2. 創建對應目錄
	logDir := fmt.Sprintf("logs/%s", currentDate)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Error creating log directory %s: %v\n", logDir, err)
		fmt.Println("Please check directory permissions and try again")
		os.Exit(1)
	}

	// 3. 檢查現有文件是否需要輪轉
	logFilePath := fmt.Sprintf("%s/%s", logDir, LogFileName)

	// 檢查日期變化（優先）
	needRotateByDate := l.currentDate != "" && l.currentDate != currentDate

	// 檢查文件大小
	needRotateBySize := false
	if info, err := os.Stat(logFilePath); err == nil {
		needRotateBySize = info.Size() >= MaxFileSize
	}

	// 如果需要輪轉
	if needRotateByDate || needRotateBySize {
		l.rotateFile(logFilePath, now)
	}

	// 4. 打開/創建 redis.log
	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Printf("Error opening log file %s: %v\n", logFilePath, err)
		fmt.Println("Please check file permissions and try again")
		os.Exit(1)
	}

	// 關閉舊文件
	if l.file != nil {
		l.file.Close()
	}

	l.file = file
	l.currentDate = currentDate
}
