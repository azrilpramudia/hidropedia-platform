package media

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 3))
	img.Set(0, 0, color.RGBA{R: 30, G: 120, B: 60, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func TestValidateImageUsesBytesAndFilename(t *testing.T) {
	data := testPNG(t)
	info, name, err := ValidateImage(`C:\fakepath\garden.PNG`, "image/png; charset=binary", data)
	if err != nil {
		t.Fatal(err)
	}
	if info.MIMEType != "image/png" || info.Width != 2 || info.Height != 3 || name != "garden.PNG" {
		t.Fatalf("unexpected validation result: %#v %q", info, name)
	}
}

func TestValidateImageRejectsSpoofedTypeAndExtension(t *testing.T) {
	data := testPNG(t)
	if _, _, err := ValidateImage("garden.jpg", "image/jpeg", data); err != ErrUnsupportedType {
		t.Fatalf("mismatch error=%v", err)
	}
	if _, _, err := ValidateImage("garden.png", "image/jpeg", data); err != ErrUnsupportedType {
		t.Fatalf("claimed MIME error=%v", err)
	}
	if _, _, err := ValidateImage("garden.png", "image/png", []byte("not an image")); err != ErrUnsupportedType {
		t.Fatalf("invalid file error=%v", err)
	}
}

func TestValidateAltText(t *testing.T) {
	if value, err := ValidateAltText("  Lettuce  "); err != nil || value == nil || *value != "Lettuce" {
		t.Fatalf("alt text=%v error=%v", value, err)
	}
	if _, err := ValidateAltText(string(bytes.Repeat([]byte("x"), 301))); err == nil {
		t.Fatal("oversized alt text accepted")
	}
}
