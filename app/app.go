package app

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/fulukon/go-work/app/configs"
	"github.com/fulukon/go-work/app/models"
	"github.com/fulukon/go-work/app/processes"
	"github.com/fulukon/go-work/app/schedules"
	"github.com/robfig/cron/v3"
)

func Run() error {

	// 環境変数の初期化
	if err := configs.InitEnv(); err != nil {
		return err
	}

	// DBの初期化
	db, err := models.NewBBoltDB(configs.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	// スケジューラ
	scheduler := schedules.NewScheduler(configs.Cron)
	if err := scheduler.Validate(); err != nil {
		return err
	}

	return runScheduler(db, scheduler)
}

func runScheduler(db *models.BBoltDB, scheduler *schedules.Scheduler) error {

	c := cron.New()
	_, err := c.AddFunc(scheduler.Cron, func() {
		processes.Execute(db, scheduler)
	})
	if err != nil {
		return err
	}
	slog.Info("スケジュールを登録しました", "cron", scheduler.Cron)

	c.Start()
	defer c.Stop()
	slog.Info("スケジュール実行を開始しました")

	// Ctrl+Cなどで終了するまで待機
	// SIGINT (Ctrl+C) と SIGTERM (終了要求) を通知対象にする
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 4. シグナルが来るまでブロックして待機
	<-sigChan

	// 5. 終了処理 (Stop)
	c.Stop()

	return nil
}
