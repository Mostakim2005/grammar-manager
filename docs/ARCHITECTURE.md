# Grammar Manager — Architecture

### [FLOW: Hotkey-Clipboard-Pipeline] | Aliases: text capture, clipboard flow
> **1-Line Summary:** Captures selected text via simulated copy, sends it to an OpenAI-compatible LLM, and pastes or displays the result while preserving the original clipboard.
* **Links:** [FEATURE: System-Wide-Grammar-Fix]
"@, System.Text.UTF8Encoding)

[System.IO.File]::WriteAllText("C:\Users\kazir\Documents\Agentic Harness\Grammar Manager\docs\DECISIONS_AND_TRAPS.md", @"
# Grammar Manager — Decisions & Traps

*(Architectural decisions and Windows hotkey/clipboard traps will be logged here as implementation begins.)*