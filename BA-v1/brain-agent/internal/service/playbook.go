package service

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Playbook represents a single executable script.
type Playbook struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"` // Extracted from script comments
}

// PlaybookExecutionResult holds the result of a playbook execution.
type PlaybookExecutionResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"` // Combined output of stdout and stderr
	ExitCode int   `json:"exitCode"`
}

// PlaybookService provides methods for managing and executing playbooks.
type PlaybookService struct {
	directory string
	logger    *slog.Logger
}

// NewPlaybookService creates a new PlaybookService.
func NewPlaybookService(directory string, logger *slog.Logger) (*PlaybookService, error) {
	// Ensure the directory exists
	info, err := os.Stat(directory)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("playbook directory does not exist: %s", directory)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("playbook path is not a directory: %s", directory)
	}
	
	return &PlaybookService{
		directory: directory,
		logger:    logger,
	}, nil
}

// ListPlaybooks scans the playbook directory and returns a list of available playbooks.
func (s *PlaybookService) ListPlaybooks() ([]Playbook, error) {
	var playbooks []Playbook

	files, err := os.ReadDir(s.directory)
	if err != nil {
		return nil, fmt.Errorf("could not read playbook directory: %w", err)
	}

	for _, file := range files {
		// We only care about executable .sh files
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sh") {
			// Check for execute permissions for the current user
			info, err := file.Info()
			if err == nil && (info.Mode()&0111 != 0) {
				playbook, err := s.parsePlaybookFile(file.Name())
				if err != nil {
					s.logger.Warn("could not parse playbook file, skipping", "file", file.Name(), "error", err)
					continue
				}
				playbooks = append(playbooks, *playbook)
			}
		}
	}
	return playbooks, nil
}

// parsePlaybookFile extracts metadata from a script file.
func (s *PlaybookService) parsePlaybookFile(fileName string) (*Playbook, error) {
	filePath := filepath.Join(s.directory, fileName)
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	playbook := &Playbook{
		ID:          strings.TrimSuffix(fileName, ".sh"),
		Name:        strings.TrimSuffix(fileName, ".sh"), // Default name
		Description: "No description provided.",
	}

	// Read first few lines to find metadata comments
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// We only scan the top of the file for comments
		if !strings.HasPrefix(line, "#") {
			break
		}
		if strings.HasPrefix(line, "# name:") {
			playbook.Name = strings.TrimSpace(strings.TrimPrefix(line, "# name:"))
		}
		if strings.HasPrefix(line, "# description:") {
			playbook.Description = strings.TrimSpace(strings.TrimPrefix(line, "# description:"))
		}
	}

	return playbook, nil
}

// ExecutePlaybook runs a specified playbook and returns its output.
func (s *PlaybookService) ExecutePlaybook(ctx context.Context, playbookID string) (*PlaybookExecutionResult, error) {
	// Security: Sanitize the ID to prevent path traversal attacks.
	// Clean the path and ensure it's just a simple name.
	cleanID := filepath.Base(playbookID)
	if cleanID != playbookID {
		return nil, fmt.Errorf("invalid playbook ID format")
	}

	scriptPath := filepath.Join(s.directory, cleanID+".sh")

	// Security: Verify the file exists and is within the intended directory.
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("playbook '%s' not found", playbookID)
	}
	
	// Set a timeout for the command execution to prevent long-running scripts
	// from hanging the server. We use the context passed from the request.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "/bin/sh", scriptPath)
	
	// Capture combined stdout and stderr
	output, err := cmd.CombinedOutput()
	
	result := &PlaybookExecutionResult{
		Message: string(output),
		Success: true,
		ExitCode: 0,
	}

	if err != nil {
		result.Success = false
		if exitErr, ok := err.(*exec.ExitError); ok {
			// Command started but returned a non-zero exit code
			result.ExitCode = exitErr.ExitCode()
		} else {
			// Command could not be started or was killed (e.g., timeout)
			result.ExitCode = -1
			result.Message += "\nExecution failed: " + err.Error()
		}
	}
	
	s.logger.Info("playbook executed", 
		"id", playbookID, 
		"success", result.Success, 
		"exit_code", result.ExitCode,
	)

	return result, nil
}
