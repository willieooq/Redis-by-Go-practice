package main

import (
	"fmt"
	"time"
)

func sayHello() {
	time.Sleep(1 * time.Second) // 模擬耗時操作
	fmt.Println("Hello from the goroutine!")
}

func main() {
	// 在函式呼叫前加上 go 關鍵字，啟動一個新的 goroutine
	go sayHello()

	fmt.Println("Hello from the main function!")

	// 為了讓 main 函式有足夠時間等待 goroutine 完成
	time.Sleep(2 * time.Second)
}
