package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"

	"redis-by-go-practice/logger"
)

func main() {
	// 命令列輸入的執行環境 go main.go --dev
	env := flag.String("env", "dev", "Enviorment: dev or prod")
	// 解析運行環境
	flag.Parse()

	if *env == "dev" {
		logger.initDev()
	} else {
		logger.initProd()
	}

	logger.INFO("Start redis on %s", *env)
	// 1. 監聽端口 6379
	listener, err := net.Listen("tcp", ":6379")

	// 2. 錯誤處理
	if err != nil {
		log.Fatal("Error listening:", err) // log.Fatal 會自動退出程序
	}

	defer listener.Close()
	log.Println("Server is listening on :6379")
	// 3. 無限循環等待連接
	for {
		// 接受新連接
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting:", err)
			continue // 繼續等待下一個連接，不要退出
		}
		log.Println("Connect Success")

		// 為每個連接啟動 goroutine
		go handleClient(conn)

	}
}

// 現在我們需要實現這個函數
func handleClient(conn net.Conn) {
	defer func() {
		conn.Close()
		fmt.Println("連線已關閉")
	}()
	// 建立一個緩衝區來存放讀取到的數據
	// 這裡我們建立一個大小為 1024 位元組的緩衝區
	buf := make([]byte, 1024)

	fmt.Println("Reading...")

	// 無限循環處理這個客戶端的請求
	for {
		// 1. 接收數據
		n, err := conn.Read(buf)

		if err != nil {
			if err == io.EOF {
				fmt.Println("Disconnect")
			} else {
				fmt.Println("Error Occur")
			}
			return
		}

		data := buf[:n]
		fmt.Printf("Recieve data : %s", string(data))

		response := "OK\n"
		conn.Write([]byte(response))
	}

}
