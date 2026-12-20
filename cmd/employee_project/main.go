package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/manishmdrdev/employee_project/internal/config"
	"github.com/manishmdrdev/employee_project/internal/http/handlers/employee"
	"github.com/manishmdrdev/employee_project/internal/storage/sqlite"
)

func main() {
	// 設定を読み込む(load the configuration)
	cfg := config.MustLoad()

	// TODO:database setup
	// TODO:setup router

	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// 新しいルーター(リクエストの振り分け役)を作成する
	// create a new router(request multiplexer)
	router := http.NewServeMux()

	// GET /api/employees -> 従業員一覧を取得するハンドラーを登録する
	// GET /api/employees -> register the handler that returns the list of employees
	router.HandleFunc("POST /api/employees", employee.New(storage))

	router.HandleFunc("GET /api/employees/{id}", employee.GetById(storage))

	// 設定ファイルのアドレスとルーターを使ってサーバーを作成する
	// create the server withthe address from the config and the router as handler
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	// サーバーを起動する。この呼び出しはサーバーが停止するまで処理をお持ち続ける
	// start the server. This call blocks until the server stops

	// 注意：この行はサーバーが停止した後にしか実行されません。
	slog.Info("Server started", slog.String("address:", cfg.Addr))

	done := make(chan os.Signal, 1)

	// syscall.SIGINT -> press the Ctrl+C in the terminal
	// syscall.SIGTERM -> kill <pid>, Docker stop, Kubernets shutting down a pod
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// サーバーを別のgoroutineで起動する(start the server in a separate goroutine)
	// ListenAndServeは停止するまで処理をブロックするため、goroutineにしないと下のシグナル持ちに進めない
	// ListenAndServe blocks until the server stops, so without a goroutine we could never reach the signal-waiting code below
	go func() {
		err := server.ListenAndServe()
		if err != nil {
			// サーバーの起動に失敗した場合はプログラムを終了する。(stop the program if the server fails to start)
			log.Fatal("Failed to start server")
		}
	}()

	// シグナルシグナルが届くまでここで待機する(メインgoroutineをブロック)
	// Block here until a shutdown signal is received
	<-done

	slog.Info("Shutting down the server")

	// シャットダウンに最大5秒の猶予を与えるタイムアウト付きcontextを作成する。
	// Create a context that gives shutdown at most 5 seconds to finish
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	// 関数終了時にリソースを解放する(Release the context's resources when the function returns)
	defer cancel()

	// 新しい接続の受付を止め、処理中のリクエストが終わるのを待ってから停止する
	// Stop accepting new connections and wait for in-flight requests to finish
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("Server shutdown successfully")

}
