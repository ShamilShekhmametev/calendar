package logger

import (
	"log"
	"os"
)

type MyLogger struct {
	file *os.File;
	infoLogger *log.Logger;
	errorLogger *log.Logger;
}

func NewLogger() *MyLogger {
	return &MyLogger{}
}

func (l *MyLogger) Init() (error) {
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if (err != nil) {
		return err
	}

	l.file = file
	l.infoLogger = log.New(l.file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	l.errorLogger = log.New(l.file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	return nil
}

func (l *MyLogger) Info(msg string) {
	l.infoLogger.Output(2, msg)
}

func (l *MyLogger) Error(msg string) {
	l.errorLogger.Output(2, msg)
}

