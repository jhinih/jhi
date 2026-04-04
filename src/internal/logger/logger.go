package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/sirupsen/logrus"
	"jhi/src/internal/config"
)

// fileHook 将日志以 JSON 格式额外写入文件，与终端彩色输出互不干扰。
type fileHook struct {
	writer    io.Writer
	formatter logrus.Formatter
	levels    []logrus.Level
}

func (h *fileHook) Levels() []logrus.Level { return h.levels }

func (h *fileHook) Fire(entry *logrus.Entry) error {
	line, err := h.formatter.Format(entry)
	if err != nil {
		return err
	}
	_, err = h.writer.Write(line)
	return err
}

// allLevels 返回 logrus 支持的全部日志级别
func allLevels() []logrus.Level {
	return []logrus.Level{
		logrus.PanicLevel,
		logrus.FatalLevel,
		logrus.ErrorLevel,
		logrus.WarnLevel,
		logrus.InfoLevel,
		logrus.DebugLevel,
		logrus.TraceLevel,
	}
}

// NewLogger 根据配置创建 logrus.Logger 实例。
//
// 格式策略：
//   - cfg.Format == "json"  → 终端也输出 JSON（适合生产环境无颜色终端）
//   - 其他（"text" / 空）  → 终端彩色输出
//
// 文件策略：
//   - cfg.Director 非空时，通过 Hook 将日志以 JSON 格式写入 <director>/<date>.log
//   - 文件与终端格式完全独立，文件不含 ANSI 颜色码
func NewLogger(cfg *config.LoggerConfig) *logrus.Logger {
	log := logrus.New()

	// ---- 1. 日志级别 ----
	level := logrus.Level(cfg.Level)
	if level > logrus.TraceLevel {
		level = logrus.TraceLevel
	}
	log.SetLevel(level)

	// ---- 2. 调用位置 ----
	if cfg.ShowLine {
		log.SetReportCaller(true)
	}

	// ---- 3. 终端格式化器 ----
	// 用配置文件中的 format 字段决定终端输出格式，不依赖 TTY 检测
	log.SetOutput(os.Stdout)
	if cfg.Format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			CallerPrettyfier: func(f *runtime.Frame) (function string, file string) {
				return "", fmt.Sprintf("%s:%d", shortPath(f.File), f.Line)
			},
		})
	} else {
		// 默认：彩色终端输出（text / 空均走此分支）
		log.SetFormatter(&TerminalFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			ShowCaller:      cfg.ShowLine,
		})
	}

	// ---- 4. 文件输出（通过 Hook，始终 JSON，不含颜色码）----
	if cfg.Director != "" {
		fileWriter, err := newDailyWriter(cfg.Director)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "[logger] 无法创建日志文件: %v\n", err)
		} else {
			jsonFmt := &logrus.JSONFormatter{
				TimestampFormat: "2006-01-02 15:04:05",
				CallerPrettyfier: func(f *runtime.Frame) (function string, file string) {
					return "", fmt.Sprintf("%s:%d", shortPath(f.File), f.Line)
				},
			}
			log.AddHook(&fileHook{
				writer:    fileWriter,
				formatter: jsonFmt,
				levels:    allLevels(),
			})
		}
	}

	return log
}

// newDailyWriter 在 dir 目录下创建或追加当天的日志文件。
// 文件命名格式：2006-01-02.log
func newDailyWriter(dir string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败 %s: %w", dir, err)
	}
	filename := filepath.Join(dir, time.Now().Format("2006-01-02")+".log")
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件失败 %s: %w", filename, err)
	}
	return f, nil
}
