package SLog

import (
	"flag"
	"fmt"
	"github.com/logrusorgru/aurora"
	"log"
	"os"
	"path/filepath"
	"sync"
)

var displayOnTermUI = false

var logStarted = false
var logPath string
var logPathFlag = flag.String("logdir", "", "Log folder")
var logFileHandle *os.File
var logMtx = sync.Mutex{}

func StartLog() {
	logMtx.Lock()
	if logStarted {
		logMtx.Unlock()
		return
	}
	if !flag.Parsed() {
		flag.Parse()
	}
	home, _ := os.UserHomeDir()
	logPath = filepath.Join(home, "SatHelperApp", "logs")
	if *logPathFlag != "" {
		logPath = *logPathFlag
	}
	logStarted = true
	if err := os.MkdirAll(logPath, 0755); err != nil {
		logMtx.Unlock()
		panic(err)
	}
	file, err := os.Create(filepath.Join(logPath, "log.txt"))
	if err != nil {
		logMtx.Unlock()
		Error("Error opening log file: %s. Won't try again...", err)
		return
	}
	logFileHandle = file
	logMtx.Unlock()
	Info(aurora.Bold("Log Started at %s . If no message appears please check the log.").String(), filepath.Join(logPath, "log.txt"))
}

func EndLog() {
	logMtx.Lock()
	defer logMtx.Unlock()

	if logFileHandle != nil {
		_ = logFileHandle.Close()
	}
}

func SetTermUiDisplay(b bool) {
	logMtx.Lock()
	defer logMtx.Unlock()
	displayOnTermUI = b
}

func Info(str string, v ...interface{}) {
	Log(str, v...)
}

func Log(str string, v ...interface{}) {
	logMtx.Lock()
	defer logMtx.Unlock()

	if displayOnTermUI {
		log.Printf("[I](fg-bold) [%s](fg-cyan)\n", fmt.Sprintf(str, v...))
	} else {
		log.Printf(aurora.Cyan("%s").String(), fmt.Sprintf(str, v...))
	}

	if logFileHandle != nil {
		_, err := logFileHandle.WriteString(aurora.Cyan(fmt.Sprintf("[I] %s\n", fmt.Sprintf(str, v...))).String())
		if err != nil {
			log.Println(err)
		}
	}
}

func Debug(str string, v ...interface{}) {
	logMtx.Lock()
	defer logMtx.Unlock()

	if displayOnTermUI {
		log.Printf("[D](fg-bold) [%s](fg-magenta)\n", fmt.Sprintf(str, v...))
	} else {
		log.Printf(aurora.Magenta("%s").String(), fmt.Sprintf(str, v...))
	}
	if logFileHandle != nil {
		_, err := logFileHandle.WriteString(aurora.Magenta(fmt.Sprintf("[D] %s\n", fmt.Sprintf(str, v...))).String())
		if err != nil {
			log.Println(err)
		}
	}
}

func Warn(str string, v ...interface{}) {
	logMtx.Lock()
	defer logMtx.Unlock()

	if displayOnTermUI {
		log.Printf("[W](fg-bold) [%s](fg-yellow)\n", fmt.Sprintf(str, v...))
	} else {
		log.Printf(aurora.Yellow("%s").String(), fmt.Sprintf(str, v...))
	}
	if logFileHandle != nil {
		_, err := logFileHandle.WriteString(aurora.Yellow(fmt.Sprintf("[W] %s\n", fmt.Sprintf(str, v...))).String())
		if err != nil {
			log.Println(err)
		}
	}
}

func Error(str string, v ...interface{}) {
	logMtx.Lock()
	defer logMtx.Unlock()

	if displayOnTermUI {
		log.Printf("[E](fg-bold) [%s](fg-red)\n", fmt.Sprintf(str, v...))
	} else {
		log.Printf(aurora.Red("%s").String(), fmt.Sprintf(str, v...))
	}
	if logFileHandle != nil {
		_, err := logFileHandle.WriteString(aurora.Red(fmt.Sprintf("[E] %s\n", fmt.Sprintf(str, v...))).String())
		if err != nil {
			log.Println(err)
		}
	}
}
