package logger

import (
	"io"
	"os"
	"strings"

	"demo/internal/config"
	"github.com/rs/zerolog"
)

const TimeFormat = "2006/01/02 15:04:05"

func New(cfg config.LogConfig, output io.Writer) zerolog.Logger {
	if output == nil {
		output = os.Stdout
	}

	zerolog.TimeFieldFormat = TimeFormat

	level, err := zerolog.ParseLevel(strings.ToLower(cfg.Level))
	if err != nil {
		level = zerolog.InfoLevel
	}

	writer := output
	if strings.EqualFold(cfg.Format, "console") {
		writer = zerolog.ConsoleWriter{
			Out:        output,
			TimeFormat: TimeFormat,
		}
	}

	return zerolog.New(writer).Level(level).With().Timestamp().Logger()
}
