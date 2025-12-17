# Implementation Plan: Edit Tool Auto-Read with Context Injection

## Overview
Implement automatic file reading before edit operations when the model attempts to edit without first reading. This will improve developer experience and teach models the correct pattern through context injection.

## Phase 1: Core Infrastructure (2 days)

### Task 1.1: Add Turn-Level File Tracking
**Location**: `internal/agent/tools/file.go`
**Goal**: Track which files have been read within a single turn

```go
// Add to file.go
var (
    fileRecords     = make(map[string]fileRecord)
    fileRecordMutex sync.RWMutex
    // NEW: track reads per turn
    turnReads       = make(map[string]map[string]bool)  // sessionID -> filePath -> true
    turnMutex       sync.RWMutex
)

func recordTurnFileRead(sessionID, path string) {
    turnMutex.Lock()
    defer turnMutex.Unlock()
    
    if _, exists := turnReads[sessionID]; !exists {
        turnReads[sessionID] = make(map[string]bool)
    }
    turnReads[sessionID][path] = true
}

func getTurnFilesRead(sessionID string) map[string]bool {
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

func resetTurnFiles(sessionID string) {
    turnMutex.Lock()
    defer turnMutex.Unlock()
    delete(turnReads, sessionID)
}
```

### Task 1.2: Modify View Tool to Track Turn-Level Reads
**Location**: `internal/agent/tools/view.go`
**Goal**: Update View tool to record reads at turn level

```go
// In NewViewTool function, after successful read:
recordFileRead(filePath)
sessionID := GetSessionFromContext(ctx)
if sessionID != "" {
    recordTurnFileRead(sessionID, filePath)
}
```

### Task 1.3: Create Context Injection Service
**Location**: `internal/agent/context_injector.go` (new file)
**Goal**: Service to handle automatic read injection

```go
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
    if !strings.Contains(toolResult.Result.Text(), "you must read the file before editing") {
        return false, nil
    }
    
    // Get files read this turn
    filesRead := getTurnFilesRead(sessionID)
    if filesRead != nil && filesRead[filePath] {
        return false, nil  // Already read this turn
    }
    
    // Perform the read operation
    viewResult, err := performViewOperation(filePath)
    if err != nil {
        return false, err
    }
    
    // Record that we performed this read
    recordTurnFileRead(sessionID, filePath)
    recordFileRead(filePath)
    
    // Return true to indicate injection happened
    return true, nil
}

func performViewOperation(filePath string) (fantasy.ToolResultContent, error) {
    // Implement actual view operation using existing View tool logic
    // This should read the file and return formatted content
}
```

## Phase 2: Integration with Agent Orchestration (3 days)

### Task 2.1: Integrate Context Injector into SessionAgent
**Location**: `internal/agent/agent.go`
**Goal**: Wire up context injector in the agent flow

```go
type sessionAgent struct {
    // ... existing fields ...
    contextInjector *ContextInjector
}

// In NewSessionAgent:
func NewSessionAgent(opts SessionAgentOptions) SessionAgent {
    agent := &sessionAgent{
        // ... existing initialization ...
        contextInjector: NewContextInjector(),
    }
    return agent
}
```

### Task 2.2: Modify OnToolResult Handler
**Location**: `internal/agent/agent.go` (around line 331)
**Goal**: Intercept tool results and inject reads when needed

```go
OnToolResult: func(result fantasy.ToolResultContent) error {
    // Check if this is an edit that failed due to no prior read
    sessionID := GetSessionFromContext(genCtx)
    if sessionID != "" && result.ToolName == "edit" && result.Result.IsError() {
        injected := c.contextInjector.InjectReadIfNeeded(
            sessionID,
            extractFilePathFromEdit(result),  // Need to implement this
            currentAssistant.LastToolCall(),
            result,
        )
        if injected {
            // Rewrite conversation history to include the injected read
            // Then retry the edit operation
            return handleInjectedRead(sessionID, result)
        }
    }
    
    // Original logic continues...
    toolResult := a.convertToToolResult(result)
    _, createMsgErr := a.messages.Create(genCtx, currentAssistant.SessionID, message.CreateMessageParams{
        Role: message.Tool,
        Parts: []message.ContentPart{
            toolResult,
        },
    })
    return createMsgErr
},
```

### Task 2.3: Implement History Rewriting
**Location**: `internal/agent/agent.go` (new helper functions)
**Goal**: Rewrite conversation history to include injected read operations

```go
func (a *sessionAgent) handleInjectedRead(sessionID string, failedEdit fantasy.ToolResultContent) error {
    // 1. Get the assistant message that attempted the edit
    // 2. Create a new user message with the injected View call
    // 3. Create a tool result message for the View operation
    // 4. Retry the original Edit operation
    // 5. Update conversation history to show: Read -> Edit sequence
    
    return nil
}
```

## Phase 3: Testing and Validation (2 days)

### Task 3.1: Unit Tests for Context Injector
**Location**: `internal/agent/context_injector_test.go`
**Goal**: Test context injection logic

```go
func TestInjectReadIfNeeded(t *testing.T) {
    injector := NewContextInjector()
    
    // Test case 1: Edit without prior read -> should inject
    // Test case 2: Edit with prior read -> should not inject
    // Test case 3: Non-edit tool -> should not inject
}
```

### Task 3.2: Integration Tests
**Location**: `internal/agent/agent_test.go`
**Goal**: Test end-to-end flow with context injection

```go
func TestEditWithoutPriorRead(t *testing.T) {
    // Set up test agent
    // Attempt edit without read
    // Verify that read is injected and edit succeeds
}
```

### Task 3.3: Regression Tests
**Location**: `internal/agent/tools/edit_test.go`
**Goal**: Ensure existing edit behavior still works correctly

```go
func TestEditWithPriorRead(t *testing.T) {
    // Verify that normal read->edit flow still works
}
```

## Phase 4: Edge Cases and Polish (2 days)

### Task 4.1: Handle Multiple Edits in One Turn
**Location**: `internal/agent/context_injector.go`
**Goal**: Ensure first edit triggers injection, subsequent edits see file as read

```go
// In InjectReadIfNeeded:
filesRead := getTurnFilesRead(sessionID)
if filesRead != nil && filesRead[filePath] {
    return false, nil  // Already injected for this turn
}
```

### Task 4.2: Handle Failed Reads
**Location**: `internal/agent/context_injector.go`
**Goal**: If auto-read fails (file not found), show the error and omit edit

```go
viewResult, err := performViewOperation(filePath)
if err != nil {
    // Create tool result showing the read failure
    // Omit the edit from being attempted
    return false, nil
}
```

### Task 4.3: Handle Concurrent Tool Calls
**Location**: `internal/agent/agent.go`
**Goal**: If model issues Read + Edit in parallel, don't inject

```go
// Check if there's already a View tool call in the same turn
if hasViewCallForFile(sessionID, filePath) {
    return false, nil  // Don't inject, view is already happening
}
```

## Phase 5: Documentation and Cleanup (1 day)

### Task 5.1: Update Tool Documentation
**Location**: `internal/agent/tools/edit.md`
**Goal**: Document the auto-read behavior

```markdown
## Auto-Read Feature

If you attempt to edit a file without first reading it, Crush will automatically read the file for you and show you its contents before proceeding with the edit. This helps ensure edits are based on current file content.
```

### Task 5.2: Add Logging
**Location**: `internal/agent/context_injector.go`
**Goal**: Log when injections occur for debugging

```go
slog.Debug("Auto-injected read before edit", 
    "file", filePath,
    "session", sessionID)
```

### Task 5.3: Code Review and Refactoring
**Goal**: Clean up implementation, remove dead code, improve error handling

## Success Metrics

1. ✅ Edit tool failures due to "no prior read" drop to ~0%
2. ✅ Model conversation history shows proper Read→Edit sequences  
3. ✅ Legitimate edit failures (bad old_string) still surface correctly
4. ✅ No performance degradation
5. ✅ Works seamlessly with existing model behavior patterns
6. ✅ All existing tests continue to pass
7. ✅ New integration tests validate the feature

## Risk Assessment

**High Risk**: 
- Conversation history rewriting could cause state inconsistencies
- Performance impact from additional file reads

**Mitigation**:
- Thorough testing with various tool call patterns
- Benchmarking to ensure no significant performance degradation
- Feature flag for easy rollback if issues arise

## Timeline

- **Phase 1**: 2 days
- **Phase 2**: 3 days  
- **Phase 3**: 2 days
- **Phase 4**: 2 days
- **Phase 5**: 1 day

**Total**: 10 days
