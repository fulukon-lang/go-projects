package processes

import (
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/fulukon/go-work/app/models"
	"github.com/fulukon/go-work/app/schedules"
	"github.com/shirou/gopsutil/cpu"
)

func Execute(db *models.BBoltDB, scheduler *schedules.Scheduler) error {
	slog.Info("▼メイン処理開始▼	")

	// CPU使用率の取得
	cpuUsage, err := getCPUUsage()
	if err != nil {
		return fmt.Errorf("CPU使用率の取得に失敗しました: %w", err)
	}

	// DBへの書き込み
	if err := db.Write("CPU", []byte("cpu"), []byte(fmt.Sprintf("%f", cpuUsage))); err != nil {
		return fmt.Errorf("DBへの書き込みに失敗しました: %w", err)
	}

	// メモリ使用率の取得
	memoryUsage, err := getMemoryUsage()
	if err != nil {
		return fmt.Errorf("メモリ使用率の取得に失敗しました: %w", err)
	}

	// DBへの書き込み
	if err := db.Write("Memory", []byte("memory"), []byte(fmt.Sprintf("%f", memoryUsage))); err != nil {
		return fmt.Errorf("DBへの書き込みに失敗しました: %w", err)
	}

	// CPU使用率の読み込み
	cpuValue, err := db.Read("CPU", []byte("cpu"))
	if err != nil {
		return fmt.Errorf("DBからの読み込みに失敗しました: %w", err)
	}
	slog.Info("CPU使用率をDBから読み込みました", "value", string(cpuValue))

	// メモリ使用率の読み込み
	memoryValue, err := db.Read("Memory", []byte("memory"))
	if err != nil {
		return fmt.Errorf("DBからの読み込みに失敗しました: %w", err)
	}
	slog.Info("メモリ使用率をDBから読み込みました", "value", string(memoryValue))

	slog.Info("▲メイン処理終了▲	")
	return nil
}

// PCのCPU使用率を取得
func getCPUUsage() (float64, error) {
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0.0, fmt.Errorf("CPU使用率の取得に失敗しました: %w", err)
	}
	return percent[0], nil
}

// PCのメモリ使用率を取得
func getMemoryUsage() (float64, error) {
	var m runtime.MemStats
	// 現在のメモリ統計を読み込む
	runtime.ReadMemStats(&m)

	return float64(m.TotalAlloc), nil
}
