package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/manishmdrdev/employee_project/internal/config"
)

func main() {
	// 設定を読み込む(load the configuration)
	cfg := config.MustLoad()

	// TODO:database setup
	// TODO:setup router

	// 新しいルーター(リクエストの振り分け役)を作成する
	// create a new router(request multiplexer)
	router := http.NewServeMux()

	// "/"へのGETリクエストを処理し、ウェルカムメッセージを返す
	// Handle GET requests to "/" and return a welcome message
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to employee api"))
	})

	// 設定ファイルのアドレスとルーターを使ってサーバーを作成する
	// create the server withthe address from the config and the router as handler
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	// サーバーを起動する。この呼び出しはサーバーが停止するまで処理をお持ち続ける
	// start the server. This call blocks until the server stops

	// 注意：この行はサーバーが停止した後にしか実行されません。
	fmt.Printf("Server started %s", cfg.HTTPServer.Addr)

	err := server.ListenAndServe()
	if err != nil {
		// サーバーの起動に失敗した場合はプログラムを終了する。(stop the program if the server fails to start)
		log.Fatal("Failed to start server")
	}

}
