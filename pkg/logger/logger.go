package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

var (
	infoLogger  *log.Logger
	errorLogger *log.Logger
)

func init() {
	infoLogger = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func Info(message string) {
	infoLogger.Println(message)
}

func Infof(format string, v ...interface{}) {
	infoLogger.Printf(format, v...)
}

func Error(message string) {
	errorLogger.Println(message)
}

func Errorf(format string, v ...interface{}) {
	errorLogger.Printf(format, v...)
}

func LogRequest(method, path string, duration time.Duration) {
	infoLogger.Printf("%s %s - %v", method, path, duration)
}

func Fatal(message string) {
	errorLogger.Fatal(message)
}

func Fatalf(format string, v ...interface{}) {
	errorLogger.Fatalf(format, v...)
}

func Print(v ...interface{}) {
	fmt.Println(v...)
}

func Printf(format string, v ...interface{}) {
	fmt.Printf(format, v...)
}
