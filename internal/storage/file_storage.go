package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type FileData interface {
	FileName() string
}

// FileHandler manages reading from and writing to the game data file.
type fileHandler[T FileData] struct {
	version       semVer
	directoryName string
	fileData      T
	mu            sync.Mutex
}

// NewFileHandler creates and initializes a new FileHandler.
func NewFileHandler[T FileData](version string) (*fileHandler[T], error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	semver, err := toSemVer(version)
	if err != nil {
		return nil, err
	}

	fh := &fileHandler[T]{
		version:       semver,
		directoryName: filepath.Join(homeDir, ".gogames"),
	}

	if _, err := os.Stat(fh.directoryName); os.IsNotExist(err) {
		os.Mkdir(fh.directoryName, os.ModePerm)
	}

	return fh, nil
}

// // SaveGameState saves the game's state to file
// func (fh *FileHandler[T]) SaveGameState(gameName string, state any) error {
// 	b, err := json.Marshal(state)
// 	if err != nil {
// 		return fmt.Errorf("failed to marshal game state: %w", err)
// 	}

// 	fileName := filepath.Join(fh.directoryName, gameName)
// 	err = os.WriteFile(fileName, b, 0644)
// 	if err != nil {
// 		return fmt.Errorf("failed to write game state file %s: %w", fileName, err)
// 	}

// 	return nil
// }

// // readFile reads the JSON data from the file into fileData.
// func (fh *FileHandler[T]) GameInProgress(gameName string) bool {
// 	_, err := os.Stat(filepath.Join(fh.directoryName, gameName))
// 	return err == nil
// }

// // readFile reads the JSON data from the file into fileData.
// func (fh *FileHandler[T]) ReadGameState(gameName string, container any) error {
// 	fh.mu.Lock()
// 	defer fh.mu.Unlock()

// 	fileName := filepath.Join(fh.directoryName, gameName)
// 	data, err := os.ReadFile(fileName)
// 	if err != nil {
// 		return fmt.Errorf("failed to read file %s: %w", fileName, err)
// 	}

// 	if err = json.Unmarshal(data, container); err != nil {
// 		return fmt.Errorf("failed to unmarshal file data: %w", err)
// 	}

// 	if fh.fileData.Players == nil {
// 		fh.fileData.Players = []universal.Player{}
// 	}

// 	return nil
// }

// readFile reads the JSON data from the file into fileData.
func (fh *fileHandler[T]) readFile() error {
	fh.mu.Lock()
	defer fh.mu.Unlock()

	data, err := os.ReadFile(fh.fileData.FileName())
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", fh.fileData.FileName(), err)
	}

	if err = json.Unmarshal(data, &fh.fileData); err != nil {
		return fmt.Errorf("failed to unmarshal file data: %w", err)
	}

	return nil
}

// saveFile writes the current fileData to the JSON file.
func (fh *fileHandler[T]) saveFile() error {
	fh.mu.Lock()
	defer fh.mu.Unlock()

	b, err := json.Marshal(fh.fileData)
	if err != nil {
		return fmt.Errorf("failed to marshal file data: %w", err)
	}

	err = os.WriteFile(fh.fileData.FileName(), b, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file %s: %w", fh.fileData.FileName(), err)
	}

	return nil
}
