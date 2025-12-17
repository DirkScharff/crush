package agent

import (
	"fmt"
	"testing"

	"charm.land/fantasy"
	"github.com/charmbracelet/crush/internal/agent/tools"
	"github.com/stretchr/testify/assert"
)

func TestContextInjector_InjectReadIfNeeded(t *testing.T) {
	injector := NewContextInjector()

	t.Run("Non-edit tool should not inject", func(t *testing.T) {
		toolCall := fantasy.ToolCall{Name: "view"}
		toolResult := createToolResultWithError("some error")

		injected, err := injector.InjectReadIfNeeded("session-123", "/path/to/file.go", toolCall, toolResult)

		assert.NoError(t, err)
		assert.False(t, injected)
	})

	t.Run("Edit with wrong error should not inject", func(t *testing.T) {
		toolCall := fantasy.ToolCall{Name: "edit"}
		toolResult := createToolResultWithError("old_string not found")

		injected, err := injector.InjectReadIfNeeded("session-123", "/path/to/file.go", toolCall, toolResult)

		assert.NoError(t, err)
		assert.False(t, injected)
	})

	t.Run("Edit with correct error but file already read should not inject", func(t *testing.T) {
		// Setup: mark file as read this turn
		tools.RecordTurnFileRead("session-123", "/path/to/file.go")
		defer tools.ResetTurnFiles("session-123")

		toolCall := fantasy.ToolCall{Name: "edit"}
		toolResult := createToolResultWithError("you must read the file before editing it. Use the View tool first")

		injected, err := injector.InjectReadIfNeeded("session-123", "/path/to/file.go", toolCall, toolResult)

		assert.NoError(t, err)
		assert.False(t, injected)
	})

	t.Run("Edit with correct error and file not read should inject", func(t *testing.T) {
		toolCall := fantasy.ToolCall{Name: "edit"}
		toolResult := createToolResultWithError("you must read the file before editing it. Use the View tool first")

		injected, err := injector.InjectReadIfNeeded("session-123", "/path/to/file.go", toolCall, toolResult)

		assert.NoError(t, err)
		assert.True(t, injected)
	})
}

func createToolResultWithError(errMsg string) fantasy.ToolResultContent {
	// Create a tool result with error content
	return fantasy.ToolResultContent{
		ToolCallID: "call-123",
		ToolName:   "edit",
		Result:     fantasy.ToolResultOutputContentError{Error: fmt.Errorf("%s", errMsg)},
	}
}
