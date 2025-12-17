package tools

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// File record to track when files were read/written
type fileRecord struct {
	path      string
	readTime  time.Time
	writeTime time.Time
}

var (
	fileRecords     = make(map[string]fileRecord)
	fileRecordMutex sync.RWMutex
	// NEW: track reads per turn
	turnReads = make(map[string]map[string]bool) // sessionID -> filePath -> true
	turnMutex sync.RWMutex
)

func RecordFileRead(path string) {
	fileRecordMutex.Lock()
	defer fileRecordMutex.Unlock()

	record, exists := fileRecords[path]
	if !exists {
		record = fileRecord{path: path}
	}
	record.readTime = time.Now()
	fileRecords[path] = record
}

func getLastReadTime(path string) time.Time {
	fileRecordMutex.RLock()
	defer fileRecordMutex.RUnlock()

	record, exists := fileRecords[path]
	if !exists {
		return time.Time{}
	}
	return record.readTime
}

func recordFileWrite(path string) {
	fileRecordMutex.Lock()
	defer fileRecordMutex.Unlock()

	record, exists := fileRecords[path]
	if !exists {
		record = fileRecord{path: path}
	}
	record.writeTime = time.Now()
	fileRecords[path] = record
}

func RecordTurnFileRead(sessionID, path string) {
	turnMutex.Lock()
	defer turnMutex.Unlock()

	if _, exists := turnReads[sessionID]; !exists {
		turnReads[sessionID] = make(map[string]bool)
	}
	turnReads[sessionID][path] = true
}

func GetTurnFilesRead(sessionID string) map[string]bool {
	turnMutex.RLock()
	defer turnMutex.RUnlock()

	if files, exists := turnReads[sessionID]; exists {
		// Return a copy
		result := make(map[string]bool)
		for k, v := range files {
			result[k] = v
		}
		return result
	}
	return nil
}

func ResetTurnFiles(sessionID string) {
	turnMutex.Lock()
	defer turnMutex.Unlock()
	delete(turnReads, sessionID)
}

// PerformActualFileRead performs an actual read of a file and returns the content
// Returns: (content string, error)
func PerformActualFileRead(filePath string) (string, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("file not found: %s", filePath)
	}

	// Check file size
	if fileInfo.Size() > 5*1024*1024 { // 5MB limit
		return "", fmt.Errorf("file too large")
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	// Convert to string and format with line numbers
	lines := strings.Split(string(content), "\n")
	var formattedLines []string
	for i, line := range lines {
		lineNum := i + 1
		numStr := fmt.Sprintf("%d", lineNum)
		if len(numStr) >= 6 {
			formattedLines = append(formattedLines, fmt.Sprintf("%s|%s", numStr, line))
		} else {
			paddedNum := fmt.Sprintf("%6s", numStr)
			formattedLines = append(formattedLines, fmt.Sprintf("%s|%s", paddedNum, line))
		}
	}

	return "<file>\n" + strings.Join(formattedLines, "\n") + "\n</file>", nil
}
