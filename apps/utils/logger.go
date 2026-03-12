package utils

import (
	"log"
	"net/http"
)

const (
	INFO  = "INFO"
	ERROR = "ERROR"
	WARN  = "WARN"
)

type Logger struct {
	Sid string
}

func (l *Logger) SetSid(r *http.Request) {
	l.Sid = r.Header.Get("X-Session-ID")
}

func (l *Logger) Log(level string, v ...any) {
	prefix := "[" + level + "]"
	if l.Sid != "" {
		prefix += "[" + l.Sid + "]"
	}

	args := []any{prefix}
	args = append(args, v...)
	log.Println(args...)
}
