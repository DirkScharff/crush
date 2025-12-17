# Edit Tool Auto-Read with Context Injection

## Problem
Small models (like devstral) frequently attempt to use the Edit tool without first reading the file, causing edit failures. This is a pattern violation that could be corrected automatically while teaching the model the correct behavior.

## Proposed Solution
When an Edit tool call fails due to "no prior read", automatically inject a Read tool call into the conversation history **before** the Edit call, making it appear as if the model executed the correct sequence all along.

## How It Works

### Current Broken Flow
```
[Turn N]
  Model: Edit tool call
  Tool:  ❌ Error: "File must be read before editing"

[Turn N+1]
  Model sees: failure message, must retry
```

### Proposed Fixed Flow
```
[Turn N - What Actually Happened]
  Model: Edit tool call
  Tool:  ❌ Failed (no prior read)

[Turn N - What Gets Shown to Model]
  Model: Read tool call (INJECTED - fake)
  Tool:  Read result with file contents (REAL - actually performed)
  Model: Edit tool call (ORIGINAL - what they actually requested)
  Tool:  Edit result (REAL - success or failure based on edit validity)
```

## Key Design Decisions

### 1. Transparent Correction
The model never sees the original failure. The context is rewritten before being returned, so from the model's perspective:
- It requested a read (it didn't, but that's what the history shows)
- Got file contents back
- Made an edit
- Got edit result (success if edit was valid, failure if old_string was wrong, etc.)

### 2. Preserves Actual Edit Failures
If the edit fails for legitimate reasons (bad old_string match, etc.), that failure is **still shown**. We only inject the missing read; we don't hide actual edit problems.

### 3. Pedagogical Benefit
On subsequent turns, the model's context includes the "corrected" sequence showing proper read→edit behavior. Over time, this reinforces the correct pattern.

## Implementation Requirements

### Where This Happens
This needs to be implemented at the **conversation orchestrator** level, where:
- Tool results are processed
- Conversation history is managed
- Context is constructed for the next model turn

### Interception Point
```
1. Model makes tool call
2. Tool executor runs
3. Tool executor detects: Edit without prior read
4. [INJECT HERE]
   a. Perform actual read
   b. Construct fake Read tool call/result
   c. Rewrite turn history to show: Read → Edit
   d. Return rewritten history
5. Model's next turn sees corrected sequence
```

### State Tracking
Need to track **within a turn** which files have been read:
- Reset at turn start
- Mark files as "read" when Read tool succeeds
- Mark files as "read" when auto-read injection happens
- Check this state before Edit operations

## Edge Cases

### Multiple Edits in One Turn
If model tries multiple edits to same file:
- First edit triggers auto-read + injection
- Subsequent edits see file as "already read"

### Failed Reads
If auto-read fails (file doesn't exist):
- Show the Read attempt + failure
- **Omit** the Edit call entirely (can't edit non-existent file)
- Model sees "tried to read, file not found"

### Concurrent Tool Calls
If model issues Read + Edit in parallel:
- No injection needed
- Process normally

## Benefits

1. **Better UX**: Small models "just work" without frustrating read-then-retry loops
2. **Pattern Learning**: Model sees correct behavior in its own history
3. **Safety Maintained**: Still validates edits, still shows legitimate failures
4. **Transparent**: No special model prompting needed

## Alternative Approaches Considered

### Auto-Read + Silent Success
Just do the read internally and return edit success without showing the read.
- ❌ Model doesn't learn the pattern
- ❌ No visibility into what was read

### Show Both Operations Separately
Return both read and edit results sequentially in one tool response.
- ❌ Non-standard tool result format
- ❌ Doesn't teach proper multi-tool sequencing

### Prompt Engineering
Tell model "always read before editing" in system prompt.
- ❌ Small models often ignore complex instructions
- ❌ Doesn't help with existing fine-tuning

## Success Criteria

- [ ] Edit tool failures due to "no prior read" drop to ~0%
- [ ] Model conversation history shows proper Read→Edit sequences
- [ ] Legitimate edit failures (bad old_string) still surface to model
- [ ] No performance degradation (auto-reads are fast)
- [ ] Works seamlessly with model's existing behavior patterns
