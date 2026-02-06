package errors

import (
	"embed"
	"fmt"
	"sync"

	"github.com/BurntSushi/toml"
)

//go:embed error.*.toml
var embeddedFiles embed.FS

// Bundle holds localized error messages
type Bundle struct {
	mu       sync.RWMutex
	messages map[string]map[string]ErrorMessage // language -> code -> message
}

// ErrorMessage represents a localized error message structure
type ErrorMessage struct {
	Message    string `toml:"message"`
	Description string `toml:"description"`
}

// NewBundle creates a new error bundle from embedded TOML files
func NewBundle() (*Bundle, error) {
	bundle := &Bundle{
		messages: make(map[string]map[string]ErrorMessage),
	}

	// Load embedded files
	entries, err := embeddedFiles.ReadDir(".")
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded files: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filename := entry.Name()
		if len(filename) < 11 || filename[:10] != "error.en." && filename[:10] != "error.id." {
			continue
		}

		// Extract language code (en, id, etc.)
		lang := filename[6:8] // error.XX.toml -> XX

		data, err := embeddedFiles.ReadFile(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to read file %s: %w", filename, err)
		}

		var messages map[string]ErrorMessage
		if err := toml.Unmarshal(data, &messages); err != nil {
			return nil, fmt.Errorf("failed to parse file %s: %w", filename, err)
		}

		bundle.mu.Lock()
		bundle.messages[lang] = messages
		bundle.mu.Unlock()
	}

	return bundle, nil
}

// GetMessage returns the localized error message for a given language and error code
func (b *Bundle) GetMessage(language string, code ErrorCode) (string, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	langMessages, ok := b.messages[language]
	if !ok {
		// Fallback to English if language not found
		langMessages, ok = b.messages["en"]
		if !ok {
			return string(code), nil
		}
	}

	msg, ok := langMessages[string(code)]
	if !ok {
		return string(code), nil
	}

	return msg.Message, nil
}

// MustGetMessage returns the localized error message or panics if not found
func (b *Bundle) MustGetMessage(language string, code ErrorCode) string {
	msg, err := b.GetMessage(language, code)
	if err != nil {
		return string(code)
	}
	return msg
}

// LocalizeError returns a localized error message from an AppError
func (b *Bundle) LocalizeError(language string, err *AppError) string {
	if err == nil {
		return ""
	}

	msg, _ := b.GetMessage(language, err.Code)
	return msg
}

// Global bundle instance
var globalBundle *Bundle
var bundleOnce sync.Once

// InitBundle initializes the global error bundle
func InitBundle() error {
	var initErr error
	bundleOnce.Do(func() {
		globalBundle, initErr = NewBundle()
	})
	return initErr
}

// GetBundle returns the global error bundle
func GetBundle() *Bundle {
	return globalBundle
}
