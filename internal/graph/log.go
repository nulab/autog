package graph

import "log/slog"

type Log struct {
	phase  int
	alg    string
	logger *slog.Logger
}

func (l *Log) SetLogger(logger *slog.Logger) {
	l.logger = logger
}

func (l *Log) SetAlg(phase int, name string) {
	l.phase = phase
	l.alg = name
}

func (l *Log) Skip(reason string) {
	l.Log("skip", reason)
}

func (l *Log) Log(key string, val any) {
	if l.logger == nil {
		return
	}
	l.logger.Info("autog", "phase", l.phase, "alg", l.alg, "key", key, "val", val)
}
