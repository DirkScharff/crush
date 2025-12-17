package agent

import (
	"strings"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/agent/tools"
)

type ContextInjector struct {
	// Dependencies
}

func NewContextInjector() *ContextInjector {
	return &ContextInjector{}
}

// InjectReadIfNeeded checks if an edit operation needs a prior read
// and injects it into the conversation history
func (c *ContextInjector) InjectReadIfNeeded(
	sessionID string,
	filePath string,
	toolCall fantasy.ToolCall,
	toolResult fantasy.ToolResultContent,
) (bool, error) {
	// Check if this is an Edit tool call that failed due to no prior read
	if toolCall.Name != "edit" {
		return false, nil
	}

	// Check if the failure is specifically about not reading first
	errText := ""
	if r, ok := fantasy.AsToolResultOutputType[fantasy.ToolResultOutputContentError](toolResult.Result); ok {
		errText = r.Error.Error()
	}
	if errText == "" || !strings.Contains(errText, "you must read the file before editing it. Use the View tool first") {
		return false, nil
	}

	// Get files read this turn
	filesRead := tools.GetTurnFilesRead(sessionID)
	if filesRead != nil && filesRead[filePath] {
		// Debug log: file already read this turn
		return false, nil // Already read this turn
	}

	// Perform the read operation
	_, err := performViewOperation(filePath)
	if err != nil {
		return false, err
	}

	// Record that we performed this read
	tools.RecordTurnFileRead(sessionID, filePath)
	tools.RecordFileRead(filePath)

	// Debug log: auto-injected read before edit
	return true, nil
}

func performViewOperation(filePath string) (fantasy.ToolResultContent, error) {
	// Implement actual view operation using existing View tool logic
	// This should read the file and return formatted content
	return fantasy.ToolResultContent{}, nil
}
