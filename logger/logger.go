package logger

import (
	"os"
	"sync"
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
