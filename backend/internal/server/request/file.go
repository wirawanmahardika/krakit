package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
)

const (
	MaxThumbnailBytes int64 = 5 << 20   // 5 MB
	MaxVideoBytes     int64 = 100 << 20 // 100 MB
)

type UploadedFile struct {
	Data        []byte
	ContentType string
	Ext         string
}

type FileRules struct {
	MaxBytes     int64
	AllowedTypes map[string]string
}

var ThumbnailFileRules = FileRules{
	MaxBytes: MaxThumbnailBytes,
	AllowedTypes: map[string]string{
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/webp": ".webp",
	},
}

var VideoFileRules = FileRules{
	MaxBytes: MaxVideoBytes,
	AllowedTypes: map[string]string{
		"video/mp4":       ".mp4",
		"video/webm":      ".webm",
		"video/quicktime": ".mov",
	},
}

func ReadValidatedFile(c fiber.Ctx, key string, rules FileRules) (*UploadedFile, error) {
	fileHeader, err := c.FormFile(key)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal mengambil file "+key)
	}
	return readAndValidateHeader(fileHeader, key, rules)
}

func ReadOptionalValidatedFile(c fiber.Ctx, key string, rules FileRules) (*UploadedFile, error) {
	fileHeader, err := c.FormFile(key)
	if err != nil {
		if errors.Is(err, fasthttp.ErrMissingFile) {
			return nil, nil
		}
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal mengambil file "+key)
	}
	return readAndValidateHeader(fileHeader, key, rules)
}

func readAndValidateHeader(fileHeader *multipart.FileHeader, key string, rules FileRules) (*UploadedFile, error) {
	if rules.MaxBytes > 0 && fileHeader.Size > rules.MaxBytes {
		return nil, fiber.NewError(
			fiber.StatusRequestEntityTooLarge,
			fmt.Sprintf("Ukuran file %s melebihi batas maksimal (%d MB)", key, rules.MaxBytes>>20),
		)
	}

	multipartFile, err := fileHeader.Open()
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal membuka file "+key)
	}
	defer multipartFile.Close()

	var reader io.Reader = multipartFile
	if rules.MaxBytes > 0 {
		reader = io.LimitReader(multipartFile, rules.MaxBytes+1)
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "Gagal membaca file "+key)
	}

	return ValidateFileBytes(data, key, rules)
}

// ValidateFileBytes validates file size and magic-byte MIME type against the allowed rules.
func ValidateFileBytes(data []byte, key string, rules FileRules) (*UploadedFile, error) {
	if len(data) == 0 {
		return nil, fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("File %s tidak boleh kosong", key))
	}
	if rules.MaxBytes > 0 && int64(len(data)) > rules.MaxBytes {
		return nil, fiber.NewError(
			fiber.StatusRequestEntityTooLarge,
			fmt.Sprintf("Ukuran file %s melebihi batas maksimal (%d MB)", key, rules.MaxBytes>>20),
		)
	}

	detectedMIME := DetectMediaMIME(data)
	ext, allowed := rules.AllowedTypes[detectedMIME]
	if !allowed {
		return nil, fiber.NewError(
			fiber.StatusBadRequest,
			fmt.Sprintf("Tipe file %s tidak didukung (%s)", key, detectedMIME),
		)
	}

	return &UploadedFile{
		Data:        data,
		ContentType: detectedMIME,
		Ext:         ext,
	}, nil
}

// DetectMediaMIME inspects magic bytes for common image and video formats.
func DetectMediaMIME(data []byte) string {
	// ISO Base Media File Format (MP4 / QuickTime MOV): "ftyp" at byte offset 4..8.
	if len(data) >= 12 && bytes.Equal(data[4:8], []byte("ftyp")) {
		if bytes.Equal(data[8:12], []byte("qt  ")) {
			return "video/quicktime"
		}
		return "video/mp4"
	}

	// WebM / EBML header: 0x1A 0x45 0xDF 0xA3
	if len(data) >= 4 && data[0] == 0x1A && data[1] == 0x45 && data[2] == 0xDF && data[3] == 0xA3 {
		return "video/webm"
	}

	return http.DetectContentType(data)
}
