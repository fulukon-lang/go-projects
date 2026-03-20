package configs

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

var (
	TimeZone string
	LogLevel slog.Level
	Cron     string
	DBPath   string
)

func InitEnv() error {
	// .env読み込み
	godotenv.Load()

	// タイムゾーン
	TimeZone = os.Getenv("TIME_ZONE")
	if TimeZone == "" {
		TimeZone = "Asia/Tokyo"
	}

	// ログレベル
	logLevelStr := os.Getenv("LOG_LEVEL")

	switch logLevelStr {
	case "DEBUG":
		LogLevel = slog.LevelDebug
	case "INFO":
		LogLevel = slog.LevelInfo
	case "WARN":
		LogLevel = slog.LevelWarn
	case "ERROR":
		LogLevel = slog.LevelError
	default:
		LogLevel = slog.LevelInfo
	}

	// JsonHandlerの初期化
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: LogLevel,
	})))

	// Cron
	Cron = os.Getenv("CRON")
	if Cron == "" {
		Cron = "* * * * *"
	}

	// DBパス
	DBPath = os.Getenv("DB_PATH")
	if DBPath == "" {
		DBPath = "./data/cache.db"
	}

	// 設定結果のログ出力
	slog.Info(
		"Environment variables loaded",
		"TimeZone", TimeZone,
		"LogLevel", LogLevel.String(),
	)

	return nil
}
