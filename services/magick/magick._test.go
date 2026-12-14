package magick

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"xn--gckvb8fzb.com/hyperuplink/errs"
)

func newTestMagick(t *testing.T) *Magick {
	t.Helper()

	if _, err := exec.LookPath("convert"); err != nil {
		t.Skip("ImageMagick's convert isn't installed")
	}
	im, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if err = im.Startup(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { im.Shutdown() })

	return im
}

func chunk(kind string, data []byte) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.BigEndian, uint32(len(data)))
	b.WriteString(kind)
	b.Write(data)
	binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(append([]byte(kind), data...)))
	return b.Bytes()
}

func TestConvertMakesAProfilePicture(t *testing.T) {
	im := newTestMagick(t)

	var src bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	img.Set(1, 1, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&src, img); err != nil {
		t.Fatal(err)
	}

	out, _, err := im.ConvertProfilePicture(context.Background(), &src, "image/png", "png")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	decoded, err := png.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	if b := decoded.Bounds(); b.Dx() != 512 || b.Dy() != 512 {
		t.Errorf("picture is %dx%d, want 512x512", b.Dx(), b.Dy())
	}
}

func TestConvertRejectsHugeDimensions(t *testing.T) {
	im := newTestMagick(t)

	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 65535)
	binary.BigEndian.PutUint32(ihdr[4:8], 65535)
	ihdr[8], ihdr[9] = 8, 2
	var src bytes.Buffer
	src.Write([]byte("\x89PNG\r\n\x1a\n"))
	src.Write(chunk("IHDR", ihdr))
	src.Write(chunk("IEND", nil))

	start := time.Now()
	if _, _, err := im.ConvertProfilePicture(context.Background(), &src, "image/png", "png"); !errors.Is(err, ErrInputRejected) {
		t.Errorf("a 65535x65535 PNG = %v, want %v", err, ErrInputRejected)
	}
	if time.Since(start) > 10*time.Second {
		t.Errorf("rejecting the huge PNG took %s", time.Since(start))
	}
}

func TestConvertReadsOnlyTheSniffedCoder(t *testing.T) {
	im := newTestMagick(t)

	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10"/></svg>`
	if _, _, err := im.ConvertProfilePicture(context.Background(), bytes.NewBufferString(svg), "image/png", "png"); !errors.Is(err, ErrInputRejected) {
		t.Errorf("an SVG passed as a PNG = %v, want %v", err, ErrInputRejected)
	}
	if _, _, err := im.ConvertProfilePicture(context.Background(), io.LimitReader(nil, 0), "image/svg+xml", "png"); err != ErrCoderUnsupported {
		t.Errorf("an SVG type = %v, want %v", err, ErrCoderUnsupported)
	}
}

func TestConvertTakesTheFirstFrameOfAnAnimatedGIF(t *testing.T) {
	im := newTestMagick(t)

	palette := color.Palette{color.Black, color.White}
	anim := &gif.GIF{}
	for range 2 {
		anim.Image = append(anim.Image, image.NewPaletted(image.Rect(0, 0, 8, 8), palette))
		anim.Delay = append(anim.Delay, 10)
	}
	var src bytes.Buffer
	if err := gif.EncodeAll(&src, anim); err != nil {
		t.Fatal(err)
	}

	out, _, err := im.ConvertProfilePicture(context.Background(), &src, "image/gif", "png")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err = png.Decode(out); err != nil {
		t.Errorf("the picture of an animated GIF isn't a PNG: %v", err)
	}
}

func smallPNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestConvertWaitsForAFreeSlot(t *testing.T) {
	im := newTestMagick(t)
	im.slotWait = 50 * time.Millisecond
	for range ConvertSlots {
		im.slots <- struct{}{}
	}

	_, _, err := im.Convert(context.Background(), bytes.NewReader(smallPNG(t)), "image/png", "png")
	if !errors.Is(err, errs.ErrRateLimited) {
		t.Errorf("a conversion with every slot taken = %v, want %v", err, errs.ErrRateLimited)
	}

	<-im.slots
	dest, _, err := im.Convert(context.Background(), bytes.NewReader(smallPNG(t)), "image/png", "png")
	if err != nil {
		t.Fatalf("a conversion with a free slot = %v", err)
	}
	dest.Close()
}

func TestConvertRejectsADamagedPicture(t *testing.T) {
	im := newTestMagick(t)

	damaged := bytes.NewBufferString("\x89PNG\r\n\x1a\n" + strings.Repeat("not a png chunk ", 64))
	if _, _, err := im.ConvertProfilePicture(context.Background(), damaged, "image/png", "png"); !errors.Is(err, ErrInputRejected) {
		t.Errorf("a damaged PNG = %v, want %v", err, ErrInputRejected)
	}

	im.convertPath = filepath.Join(t.TempDir(), "no-convert-here")
	if _, _, err := im.ConvertProfilePicture(context.Background(), damaged, "image/png", "png"); err == nil || errors.Is(err, ErrInputRejected) {
		t.Errorf("a missing convert = %v, want an error that isn't %v", err, ErrInputRejected)
	}
}

func TestAKilledConversionIsNotTheInputsFault(t *testing.T) {
	im := newTestMagick(t)

	slow := filepath.Join(t.TempDir(), "convert")
	if err := os.WriteFile(slow, []byte("#!/bin/sh\nsleep 5\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	im.convertPath = slow

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, _, err := im.ConvertProfilePicture(ctx, bytes.NewBufferString("\x89PNG\r\n\x1a\n"), "image/png", "png")
	if err == nil || errors.Is(err, ErrInputRejected) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a killed conversion = %v, want the deadline and not %v", err, ErrInputRejected)
	}
}
