package app

import (
	"bytes"
	"mime/multipart"
	"os"
	"strings"
	"testing"
)

func callReadTaskImage(t *testing.T, name string, data []byte) ([]byte, error) {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "upload-*")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(data); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	return readTaskImage(f, &multipart.FileHeader{Filename: name})
}

func TestReadTaskImageAcceptsJPGUpTo500KB(t *testing.T) {
	jpg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 100)...)
	for _, name := range []string{"shot.jpg", "SHOT.JPEG"} {
		got, err := callReadTaskImage(t, name, jpg)
		if err != nil {
			t.Fatalf("%s rejected: %v", name, err)
		}
		if !bytes.Equal(got, jpg) {
			t.Fatalf("%s content changed", name)
		}
	}
	exact := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{2}, maxAttachSize-4)...)
	if _, err := callReadTaskImage(t, "exact.jpg", exact); err != nil {
		t.Fatalf("exact 500KB rejected: %v", err)
	}
}

func TestReadTaskImageRejectsWrongFormatAndSize(t *testing.T) {
	png := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}, bytes.Repeat([]byte{0}, 64)...)
	if _, err := callReadTaskImage(t, "image.png", png); err == nil || !strings.Contains(err.Error(), "فرمت") {
		t.Fatalf("png with .png ext: expected format error, got %v", err)
	}
	if _, err := callReadTaskImage(t, "fake.jpg", png); err == nil || !strings.Contains(err.Error(), "فرمت") {
		t.Fatalf("png content with .jpg ext: expected format error, got %v", err)
	}
	jpg := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 100)...)
	if _, err := callReadTaskImage(t, "shot.gif", jpg); err == nil || !strings.Contains(err.Error(), "فرمت") {
		t.Fatalf("gif ext: expected format error, got %v", err)
	}
	big := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{3}, maxAttachSize)...)
	if _, err := callReadTaskImage(t, "big.jpg", big); err == nil || !strings.Contains(err.Error(), "۵۰۰") {
		t.Fatalf("oversized jpg: expected size error, got %v", err)
	}
	if _, err := callReadTaskImage(t, "empty.jpg", nil); err == nil {
		t.Fatalf("empty file should be rejected")
	}
}
