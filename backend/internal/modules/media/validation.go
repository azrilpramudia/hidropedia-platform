package media

import (
	"bytes"
	"fmt"
	_ "golang.org/x/image/webp"
	"image"
	"mime"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxImageDimension = 8000
const maxImagePixels = 40_000_000

func ValidateImage(name, claimedType string, data []byte) (ImageInfo, string, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return ImageInfo{}, "", ErrUnsupportedType
	}
	if config.Width < 1 || config.Height < 1 || config.Width > maxImageDimension || config.Height > maxImageDimension || int64(config.Width)*int64(config.Height) > maxImagePixels {
		return ImageInfo{}, "", ErrInvalidDimensions
	}
	mimeType, extension := formatMetadata(format)
	if mimeType == "" {
		return ImageInfo{}, "", ErrUnsupportedType
	}
	if claimedType != "" {
		parsedType, _, parseErr := mime.ParseMediaType(claimedType)
		if parseErr != nil || !strings.EqualFold(parsedType, mimeType) {
			return ImageInfo{}, "", ErrUnsupportedType
		}
	}
	name = strings.ReplaceAll(name, "\\", "/")
	fileExtension := strings.ToLower(filepath.Ext(filepath.Base(name)))
	if fileExtension != extension && !(mimeType == "image/jpeg" && fileExtension == ".jpeg") {
		return ImageInfo{}, "", ErrUnsupportedType
	}
	originalName := cleanFilename(name)
	if originalName == "" {
		return ImageInfo{}, "", ErrUnsupportedType
	}
	return ImageInfo{MIMEType: mimeType, Extension: extension, Width: config.Width, Height: config.Height}, originalName, nil
}

func formatMetadata(format string) (string, string) {
	switch format {
	case "jpeg":
		return "image/jpeg", ".jpg"
	case "png":
		return "image/png", ".png"
	case "webp":
		return "image/webp", ".webp"
	default:
		return "", ""
	}
}

func cleanFilename(value string) string {
	base := filepath.Base(strings.ReplaceAll(value, "\\", "/"))
	var cleaned strings.Builder
	for _, r := range base {
		if !unicode.IsControl(r) {
			cleaned.WriteRune(r)
		}
	}
	name := strings.TrimSpace(cleaned.String())
	if utf8.RuneCountInString(name) > 255 {
		name = string([]rune(name)[:255])
	}
	return name
}

func ValidateAltText(value string) (*string, error) {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) > 300 {
		return nil, fmt.Errorf("alt_text must be at most 300 characters")
	}
	if value == "" {
		return nil, nil
	}
	return &value, nil
}
