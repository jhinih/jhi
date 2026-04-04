package logger

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
)

// ANSI 颜色码
const (
	colorReset     = "\033[0m"
	colorGray      = "\033[90m"  // Trace / Debug
	colorGreen     = "\033[32m"  // Info
	colorYellow    = "\033[33m"  // Warn
	colorRed       = "\033[31m"  // Error
	colorBoldRed   = "\033[1;31m" // Fatal / Panic
	colorCyan      = "\033[36m"  // 时间戳
	colorLightBlue = "\033[94m"  // 调用位置
)

// levelColor 返回对应级别的颜色码
func levelColor(level logrus.Level) string {
	switch level {
	case logrus.TraceLevel, logrus.DebugLevel:
		return colorGray
	case logrus.InfoLevel:
		return colorGreen
	case logrus.WarnLevel:
		return colorYellow
	case logrus.ErrorLevel:
		return colorRed
	case logrus.FatalLevel, logrus.PanicLevel:
		return colorBoldRed
	default:
		return colorReset
	}
}

// levelTag 返回固定宽度的级别标签，如 [INFO ]
func levelTag(level logrus.Level) string {
	tag := strings.ToUpper(level.String())
	// 对齐到 5 个字符宽度
	return fmt.Sprintf("[%-5s]", tag)
}

// TerminalFormatter 带 ANSI 颜色的终端日志格式化器。
// 输出示例：
//
//	2026-04-04 19:22:01  [INFO ]  initialize/init.go:28  配置文件路径为 ./config/config.yaml
type TerminalFormatter struct {
	// TimestampFormat 时间格式，留空使用 "2006-01-02 15:04:05"
	TimestampFormat string
	// ShowCaller 是否打印调用文件名+行号（由 logger.SetReportCaller 控制来源）
	ShowCaller bool
}

// Format 实现 logrus.Formatter 接口
func (f *TerminalFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	tsFormat := f.TimestampFormat
	if tsFormat == "" {
		tsFormat = "2006-01-02 15:04:05"
	}

	var buf bytes.Buffer

	// 时间
	buf.WriteString(colorCyan)
	buf.WriteString(entry.Time.Format(tsFormat))
	buf.WriteString(colorReset)
	buf.WriteString("  ")

	// 级别
	color := levelColor(entry.Level)
	buf.WriteString(color)
	buf.WriteString(levelTag(entry.Level))
	buf.WriteString(colorReset)
	buf.WriteString("  ")

	// 调用位置（ShowCaller && entry.Caller 不为 nil）
	if f.ShowCaller && entry.Caller != nil {
		// 取相对于项目根的短路径，至多保留最后两段 dir/file.go:line
		file := entry.Caller.File
		short := shortPath(file)
		buf.WriteString(colorLightBlue)
		buf.WriteString(fmt.Sprintf("%s:%d", short, entry.Caller.Line))
		buf.WriteString(colorReset)
		buf.WriteString("  ")
	}

	// 消息正文
	buf.WriteString(color)
	buf.WriteString(entry.Message)
	buf.WriteString(colorReset)

	// 附加字段（WithField/WithFields）
	if len(entry.Data) > 0 {
		buf.WriteString("  ")
		buf.WriteString(colorGray)
		first := true
		for k, v := range entry.Data {
			if !first {
				buf.WriteString(", ")
			}
			buf.WriteString(fmt.Sprintf("%s=%v", k, v))
			first = false
		}
		buf.WriteString(colorReset)
	}

	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

// shortPath 从绝对路径中取最后两段，如 initialize/init.go
func shortPath(fullPath string) string {
	dir := filepath.Dir(fullPath)
	parent := filepath.Base(dir)
	file := filepath.Base(fullPath)
	if parent == "." || parent == "" {
		return file
	}
	return parent + "/" + file
}
