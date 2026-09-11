package filesystem

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// owns the active daily log file and its filesystem lifecycle.
type DailyLog struct {
	current *os.File
}

// creates today's directory tree, opens its log file, and passes it to onOpen.
func (d *DailyLog) Open(root string, onOpen func(io.Writer)) error {

	filePath, err := createLogPath(root, time.Now())

	if err != nil {
		return err
	}

	d.setLoggerPath(filePath, onOpen)

	return nil
}

// RotateDaily opens a new log file at each local midnight.
func (d *DailyLog) RotateDaily(root func() string, onOpen func(io.Writer)) {
	for {
		now := time.Now()
		nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
		durationUntilMidnight := time.Until(nextMidnight)

		time.Sleep(durationUntilMidnight)

		if err := d.Open(root(), onOpen); err != nil {
			log.Printf("Error creating log path: %v\n", err)
		} else {
			log.Println("Log path created successfully.")
		}
	}
}

// Close closes the active daily log file.
func (d *DailyLog) Close() error {
	return d.current.Close()
}

func (d *DailyLog) setLoggerPath(path string, onOpen func(io.Writer)) {
	if d.current != nil {
		if d.current.Close() != nil {
			log.Println("Error closing log file.")
		}
	}

	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("error opening file: %v", err)
	}

	d.current = f
	onOpen(d.current)

	log.Println("Daily Logging started")
}

func createLogPath(root string, now time.Time) (string, error) {
	year := now.Format("2006")
	month := now.Format("01")
	day := now.Format("02")

	dirPath := filepath.Join(root, year, month)
	filePath := filepath.Join(dirPath, day+".txt")

	if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	return filePath, nil
}
