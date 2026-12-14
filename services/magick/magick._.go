package magick

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"xn--gckvb8fzb.com/hyperuplink/errs"
)

const (
	ConvertTimeout = 30 * time.Second
	ConvertSlots   = 2
	ConvertWait    = 5 * time.Second
)

var (
	ErrCoderUnsupported = errors.New("err_magick_coder_unsupported")
	ErrInputRejected    = errors.New("err_magick_input_rejected")
)

var coders = map[string]string{
	"image/gif":  "gif",
	"image/jpeg": "jpeg",
	"image/png":  "png",
	"image/webp": "webp",
	"gif":        "gif",
	"jpg":        "jpeg",
	"jpeg":       "jpeg",
	"png":        "png",
	"webp":       "webp",
}

var limits = []string{
	"-limit", "memory", "256MiB",
	"-limit", "map", "512MiB",
	"-limit", "area", "64MP",
	"-limit", "width", "8192",
	"-limit", "height", "8192",
	"-limit", "time", "20",
	"-limit", "disk", "1GiB",
}

type Magick struct {
	convertPath string
	tmpDir      string
	slots       chan struct{}
	slotWait    time.Duration
}

func New() (im *Magick, err error) {
	im = new(Magick)
	im.slots = make(chan struct{}, ConvertSlots)
	im.slotWait = ConvertWait

	if im.convertPath, err = exec.LookPath("convert"); err != nil {
		return nil, err
	}

	return im, nil
}

func (im *Magick) Startup() (err error) {
	im.tmpDir, err = os.MkdirTemp("", "hyperuplink-*")
	return err
}

func (im *Magick) Shutdown() (err error) {
	if im.tmpDir != "" {
		err = os.RemoveAll(im.tmpDir)
	}
	return err
}

func (im *Magick) Convert(
	ctx context.Context,
	src io.Reader,
	fromType string,
	toFormatExt string,
	args ...string,
) (
	dest io.ReadSeekCloser,
	destName string,
	err error,
) {
	inCoder, ok := coders[fromType]
	if !ok {
		return nil, "", ErrCoderUnsupported
	}
	outCoder, ok := coders[toFormatExt]
	if !ok {
		return nil, "", ErrCoderUnsupported
	}

	wait := time.NewTimer(im.slotWait)
	defer wait.Stop()
	select {
	case im.slots <- struct{}{}:
		defer func() { <-im.slots }()
	case <-wait.C:
		return nil, "", errs.ErrRateLimited
	case <-ctx.Done():
		return nil, "", ctx.Err()
	}

	work, err := os.MkdirTemp(im.tmpDir, "convert-*")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(work)

	srcName := filepath.Join(work, "source")
	srcFile, err := os.Create(srcName)
	if err != nil {
		return nil, "", err
	}
	_, err = io.Copy(srcFile, src)
	if cerr := srcFile.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, "", err
	}

	outName := filepath.Join(work, "output."+toFormatExt)

	params := append([]string{}, limits...)
	params = append(params, inCoder+":"+srcName+"[0]", "-strip")
	params = append(params, args...)
	params = append(params, outCoder+":"+outName)

	ctx, cancel := context.WithTimeout(ctx, ConvertTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, im.convertPath, params...)
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"TMPDIR=" + work,
		"MAGICK_TEMPORARY_PATH=" + work,
	}
	cmd.WaitDelay = time.Second
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, "", fmt.Errorf("%w: %w", ctx.Err(), err)
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, "", fmt.Errorf("%w: %w", ErrInputRejected, err)
		}
		return nil, "", err
	}

	destFile, err := os.CreateTemp(im.tmpDir, "converted.*."+toFormatExt)
	if err != nil {
		return nil, "", err
	}
	out, err := os.Open(outName)
	if err != nil {
		destFile.Close()
		os.Remove(destFile.Name())
		return nil, "", err
	}
	_, err = io.Copy(destFile, out)
	out.Close()
	if err == nil {
		_, err = destFile.Seek(0, io.SeekStart)
	}
	if err != nil {
		destFile.Close()
		os.Remove(destFile.Name())
		return nil, "", err
	}

	return destFile, destFile.Name(), nil
}

func (im *Magick) ConvertProfilePicture(
	ctx context.Context,
	src io.Reader,
	fromType string,
	toFormatExt string,
) (
	dest io.ReadSeekCloser,
	destName string,
	err error,
) {
	return im.Convert(ctx, src, fromType, toFormatExt,
		"-resize", "512x512^",
		"-gravity", "Center",
		"-extent", "512x512",
	)
}
