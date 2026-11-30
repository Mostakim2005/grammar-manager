package win32

import "context"

// OSBridge abstracts Windows-specific Win32 syscalls so the pipeline is unit-testable.
type OSBridge interface {
	WaitModifiersReleased(ctx context.Context) error
	ForegroundProcessName() (string, error)
	SnapshotClipboardText() (string, bool, error)
	RestoreClipboardText(text string, hadText bool) error
	CopySelection(ctx context.Context) (string, error)
	WriteClipboardText(text string) error
	PasteClipboard() error
	ShowToast(title, message string) error
}