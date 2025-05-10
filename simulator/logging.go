package simulator

import (
	"fmt"
	"log"
	"os"
)

type Logging struct {
	name    string
	logger  *log.Logger
	logFile *os.File
}

func NewLogger(name string, logFile *os.File) *Logging {
	return &Logging{
		name:   name,
		logger: log.New(logFile, "", 0),
	}
}

func (l *Logging) Log(currentTime float64, msg string) {
	l.logger.Printf("[%s][%f] %s", l.name, currentTime, msg)
}

func (l *Logging) Logf(currentTime float64, msg string, args ...interface{}) {
	msg = fmt.Sprintf(msg, args...)
	l.logger.Printf("[%s][%f] %s", l.name, currentTime, msg)
}

func (l *Logging) Close() {
	l.logFile.Close()
}
