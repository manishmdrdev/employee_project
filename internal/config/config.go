package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// HTTP サーバーの設定を保守する
// HTTPServer holds the HTTP server settings
type HTTPServer struct {
	// 持ち受けるアドレス(ホスト：ポート)(Address to listen on (host:port))
	Addr string `yaml:"address" env-required :"true"`
}

// local.ymalから読み込まれるアプリ全体の設定(config is the root configuration loaded from local.ymal)
type Config struct {
	// 実行環境(running environment)
	Env string `yaml:"env" env:"ENV" env-required:"true"`
	// データベースファイルパス(path to the database file)
	Storage_path string `yaml:"storage_path" env-required:"true"`
	// 埋め込まれたHTTPサーバーの設定(embedded HTTP server settings)
	HTTPServer `yaml:"http_server"`
}

// 設定を読み込んで返す(Mustload loads the configuration and returns)
// 読み込みに失敗した場合はプログラムを終了する(it terminates the program if loading fails)
func MustLoad() *Config {
	// 設定ファイルのパス(path to the config file)
	var configPath string

	// まず環境変数 CONFIG_PATHから取得する(First, try the CONFIG_PATH environment variable)
	configPath = os.Getenv("CONFIG_PATH")

	// 環境変数が空の場合は、コマンドラインフラグから取得する。
	// if the environment variable is empty, fall back to the command-line flag
	if configPath == "" {
		flags := flag.String("config", "", "path to the configuration file")
		flag.Parse()
		configPath = *flags

		// どちらも設定されていない場合は、プログラムを終了する(if neither is set, stop the program)
		if configPath == "" {
			log.Fatal("Config path is not set")
		}
	}

	// 設定ファイルが存在するか確認する(check that the config file exits)
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	// ファイルを読み込み、Config構造体に値を設定する(read the file and fill the Config struct)
	var cfg Config
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("can not read config file: %s", err.Error())
	}

	// 読み込んだ設定へのポインタを返す(return a pointer to the loading config)
	return &cfg
}
