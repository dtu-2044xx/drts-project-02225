package logging

import (
	"fmt"
	"log"
	"os"
)

type Logging struct {
	name   string
	logger *log.Logger
}

func NewLogger(name string, logFile *os.File) *Logging {
	return &Logging{
		name:   name,
		logger: log.New(logFile, "", log.LstdFlags),
	}
}

func (l *Logging) Log(msg string) {
	l.logger.Printf("[%s] %s", l.name, msg)
}

func (l *Logging) Logf(msg string, args ...interface{}) {
	msg = fmt.Sprintf(msg, args...)
	l.logger.Printf("[%s] %s", l.name, msg)
}
