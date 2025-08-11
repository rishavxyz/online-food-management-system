package logger

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
}

func Debug(f string, a ...any) {
	log.Debug().Msgf(f, a...)
}

func Info(f string, a ...any) {
	log.Info().Msgf(f, a...)
}

func Warn(f string, a ...any) {
	log.Warn().Msgf(f, a...)
}

func Error(f string, a ...any) {
	log.Error().Msgf(f, a...)
}

func Fatal(f string, a ...any) {
	log.Fatal().Msgf(f, a...)
}
