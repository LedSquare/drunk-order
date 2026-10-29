package logger

import (
	"fmt"
	"log/slog"
)

type config struct {
	Level        slog.Level
	Format       Format
	AddSource    bool
	Channel      OutputType
	ErrorChannel OutputType
}

func NewConfig(
	level string,
	format string,
	addSource bool,
	channel string,
	errorChannel string,
) (cfg *config, err error) {
	var sl slog.Level
	cfg = nil

	if err = sl.UnmarshalText([]byte(level)); err != nil {
		return cfg, err
	}

	switch Format(format) {
	case FormatText:
	case FormatJSON:
	default:
		err = fmt.Errorf("unsupported format: %s", format)
		return cfg, err
	}

	switch OutputType(channel) {
	case OutputStdout:
	case OutputStderr:
	case OutputFile:
	case OutputDiscard:
	default:
		err = fmt.Errorf("unsupported channel: %s", channel)
		return cfg, err
	}

	switch OutputType(errorChannel) {
	case OutputStdout:
	case OutputStderr:
	case OutputFile:
	case OutputDiscard:
	default:
		err = fmt.Errorf("unsupported error channel: %s", errorChannel)
		return cfg, err
	}

	cfg = &config{
		Level:        sl,
		Format:       Format(format),
		AddSource:    addSource,
		Channel:      OutputType(channel),
		ErrorChannel: OutputType(errorChannel),
	}

	return cfg, nil
}
