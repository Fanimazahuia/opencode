package clipboard

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang.design/x/clipboard"
)

var initialized bool

// Init initializes the clipboard. Must be called once before using ReadImage.
func Init() error {
	if initialized {
		return nil
	}
	if err := clipboard.Init(); err != nil {
		return fmt.Errorf("failed to initialize clipboard: %w", err)
	}
	initialized = true
	return nil
}

// ReadImage reads image data from the clipboard.
// Returns the image bytes as PNG, or nil if no image is available.
func ReadImage() []byte {
	if !initialized {
		if err := Init(); err != nil {
			return nil
		}
	}
	return clipboard.Read(clipboard.FmtImage)
}

// SaveImageToTemp saves image bytes to a temporary file and returns the path.
// The caller is responsible for cleaning up the file when done.
func SaveImageToTemp(data []byte) (string, error) {
	// Create temp file with timestamp for uniqueness
	filename := fmt.Sprintf("clipboard_%d.png", time.Now().UnixNano())
	tmpPath := filepath.Join(os.TempDir(), filename)

	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write temp image: %w", err)
	}

	return tmpPath, nil
}

// DetectMimeType detects the MIME type of image data.
func DetectMimeType(data []byte) string {
	mimeType := http.DetectContentType(data)
	// The clipboard library returns PNG format
	if mimeType == "application/octet-stream" {
		return "image/png"
	}
	return mimeType
}
