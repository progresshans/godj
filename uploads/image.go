package uploads

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"reflect"

	"github.com/gen2brain/pngn"
)

// ImageLimits bounds encoded input and decoded dimensions before allocation.
// Zero entries use the defaults below. Limits are per inspection; applications
// also own admission and the number of concurrent requests. Decoders cooperate
// with context at reads; they are not forcibly interrupted during pixel work.
type ImageLimits struct {
	MaxBytes       int64
	MaxWidth       int
	MaxHeight      int
	MaxPixels      int64
	MaxFrames      int
	MaxTotalPixels int64
}

func (limits ImageLimits) Normalize() (ImageLimits, error) {
	defaults := ImageLimits{16 << 20, 16384, 16384, 8 << 20, 128, 32 << 20}
	if limits.MaxBytes == 0 {
		limits.MaxBytes = defaults.MaxBytes
	}
	if limits.MaxWidth == 0 {
		limits.MaxWidth = defaults.MaxWidth
	}
	if limits.MaxHeight == 0 {
		limits.MaxHeight = defaults.MaxHeight
	}
	if limits.MaxPixels == 0 {
		limits.MaxPixels = defaults.MaxPixels
	}
	if limits.MaxFrames == 0 {
		limits.MaxFrames = defaults.MaxFrames
	}
	if limits.MaxTotalPixels == 0 {
		limits.MaxTotalPixels = defaults.MaxTotalPixels
	}
	// The ceiling also prevents integer overflow on supported 32-bit targets.
	if limits.MaxBytes < 1 || limits.MaxBytes > 64<<20 || limits.MaxWidth < 1 || limits.MaxWidth > 65535 || limits.MaxHeight < 1 || limits.MaxHeight > 65535 || limits.MaxPixels < 1 || limits.MaxPixels > 32<<20 || limits.MaxFrames < 1 || limits.MaxFrames > 1024 || limits.MaxTotalPixels < 1 || limits.MaxTotalPixels > 64<<20 {
		return ImageLimits{}, &Error{Code: "invalid_image_limits"}
	}
	return limits, nil
}

// ImageInfo is verified content metadata, independent of the client MIME type
// and filename. Verification does not sanitize or re-encode the original bytes.
type ImageInfo struct {
	format                string
	width, height, frames int
}

func (info ImageInfo) FormatName() string { return info.format }
func (info ImageInfo) Width() int         { return info.width }
func (info ImageInfo) Height() int        { return info.height }
func (info ImageInfo) Frames() int        { return info.frames }
func (info ImageInfo) Valid() bool        { return info.format != "" }
func (info ImageInfo) ContentType() string {
	if !info.Valid() {
		return ""
	}
	return "image/" + info.format
}
func (ImageInfo) Format(state fmt.State, _ rune) { fmt.Fprint(state, "uploads.ImageInfo{redacted}") }

// InspectImage opens and closes its own upload reader, leaving every other
// reader's cursor unchanged. Only JPEG and static PNG are admitted. Limits
// are applied before pixel decoding. I/O, lifetime and cancellation errors
// remain operational errors. Decoded pixels never escape the inspection.
func InspectImage(ctx context.Context, file File, limits ImageLimits) (info ImageInfo, err error) {
	if nilImageValue(ctx) {
		return ImageInfo{}, &Error{Code: "invalid_context"}
	}
	if err := ctx.Err(); err != nil {
		return ImageInfo{}, err
	}
	limits, err = limits.Normalize()
	if err != nil {
		return ImageInfo{}, err
	}
	if !file.Valid() {
		return ImageInfo{}, &Error{Code: "invalid_file"}
	}
	if file.Size() > limits.MaxBytes {
		return ImageInfo{}, &Error{Code: "image_bytes"}
	}
	reader, err := file.Open(ctx)
	if err != nil {
		return ImageInfo{}, err
	}
	defer func() {
		if closeErr := reader.Close(); closeErr != nil {
			info, err = ImageInfo{}, errors.Join(err, closeErr)
		}
	}()
	content, err := readImageContent(ctx, reader, limits.MaxBytes, file.Size())
	if err != nil {
		return ImageInfo{}, err
	}
	return inspectImageBytes(ctx, content, limits)
}

// InspectImageReader consumes a borrowed reader from its current position to
// EOF. It does not seek, close, or retain the reader. The caller owns that
// lifetime and any metadata/length checks; InspectImage owns an upload reader.
// Reading uses at most MaxBytes plus one overflow probe byte, and every read
// and decoding stage observes ctx. A reader must honor cancellation while its
// own Read is blocked; inspection does not create a detached goroutine.
func InspectImageReader(ctx context.Context, reader io.Reader, limits ImageLimits) (ImageInfo, error) {
	if nilImageValue(ctx) {
		return ImageInfo{}, &Error{Code: "invalid_context"}
	}
	if err := ctx.Err(); err != nil {
		return ImageInfo{}, err
	}
	limits, err := limits.Normalize()
	if err != nil {
		return ImageInfo{}, err
	}
	if nilImageValue(reader) {
		return ImageInfo{}, &Error{Code: "invalid_reader"}
	}
	content, err := readImageContent(ctx, reader, limits.MaxBytes, -1)
	if err != nil {
		return ImageInfo{}, err
	}
	return inspectImageBytes(ctx, content, limits)
}

func readImageContent(ctx context.Context, reader io.Reader, maxBytes, exactSize int64) ([]byte, error) {
	limit := maxBytes
	if exactSize >= 0 {
		limit = min(limit, exactSize)
	}
	content := make([]byte, 0, min(int(limit), 32*1024))
	var buffer [32 * 1024]byte
	emptyReads := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		remaining := limit - int64(len(content))
		want := min(int64(len(buffer)), remaining+1)
		n, readErr := reader.Read(buffer[:int(want)])
		if n < 0 || n > int(want) {
			return nil, &Error{Code: "image_read_failed", Cause: &Error{Code: "invalid_read_count", Cause: readErr}}
		}
		if readErr != nil && readErr != io.EOF {
			return nil, &Error{Code: "image_read_failed", Cause: readErr}
		}
		if int64(n) > remaining {
			if exactSize >= 0 {
				return nil, &Error{Code: "image_read_failed"}
			}
			return nil, &Error{Code: "image_bytes"}
		}
		if n > cap(content)-len(content) {
			capacity := min(int(limit), max(len(content)+n, 2*cap(content)))
			grown := make([]byte, len(content), capacity)
			copy(grown, content)
			content = grown
		}
		content = append(content, buffer[:n]...)
		if readErr == io.EOF {
			if exactSize >= 0 && int64(len(content)) != exactSize {
				return nil, &Error{Code: "image_read_failed", Cause: io.ErrUnexpectedEOF}
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return content, nil
		}
		if n == 0 {
			emptyReads++
			if emptyReads == 100 {
				return nil, &Error{Code: "image_read_failed", Cause: io.ErrNoProgress}
			}
		} else {
			emptyReads = 0
		}
	}
}

func nilImageValue(input any) bool {
	if input == nil {
		return true
	}
	switch value := reflect.ValueOf(input); value.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Chan, reflect.Func, reflect.Map, reflect.Slice:
		return value.IsNil()
	}
	return false
}

type imageReader struct {
	ctx context.Context
	*bytes.Reader
}

func (r imageReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(p)
}
func (r imageReader) ReadByte() (byte, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.ReadByte()
}

func inspectImageBytes(ctx context.Context, content []byte, limits ImageLimits) (ImageInfo, error) {
	reader := func() imageReader { return imageReader{ctx, bytes.NewReader(content)} }
	var format string
	var config func(io.Reader) (image.Config, error)
	var decode func(io.Reader) (image.Image, error)
	switch {
	case bytes.HasPrefix(content, []byte("\xff\xd8")):
		format, config, decode = "jpeg", jpeg.DecodeConfig, jpeg.Decode
	case bytes.HasPrefix(content, []byte("\x89PNG\r\n\x1a\n")):
		format, config, decode = "png", png.DecodeConfig, png.Decode
		animated, err := pngn.Animated(reader())
		if err := ctx.Err(); err != nil {
			return ImageInfo{}, err
		}
		if err != nil {
			return ImageInfo{}, &Error{Code: "invalid_image", Cause: err}
		}
		if animated {
			return ImageInfo{}, &Error{Code: "unsupported_image"}
		}
	default:
		if excludedImageFormat(content) {
			return ImageInfo{}, &Error{Code: "unsupported_image"}
		}
		return ImageInfo{}, &Error{Code: "invalid_image"}
	}
	metadata, err := config(reader())
	if err != nil {
		return ImageInfo{}, imageDecodeError(ctx, err)
	}
	if !limits.dimensions(metadata.Width, metadata.Height) || int64(metadata.Width)*int64(metadata.Height) > limits.MaxTotalPixels {
		return ImageInfo{}, &Error{Code: "image_pixels"}
	}
	pixels := reader()
	decoded, err := decode(pixels)
	if err != nil {
		return ImageInfo{}, imageDecodeError(ctx, err)
	}
	if err := ctx.Err(); err != nil {
		return ImageInfo{}, err
	}
	if decoded.Bounds().Dx() != metadata.Width || decoded.Bounds().Dy() != metadata.Height || (format == "png" && pixels.Len() != 0) {
		return ImageInfo{}, &Error{Code: "invalid_image"}
	}
	return ImageInfo{format, metadata.Width, metadata.Height, 1}, nil
}

// Identify retired formats only to explain the rejection. No codec is
// selected by a filename, a client MIME type, or global image registration.
func excludedImageFormat(content []byte) bool {
	switch http.DetectContentType(content) {
	case "image/gif", "image/bmp", "image/webp":
		return true
	}
	if len(content) < 4 {
		return false
	}
	switch string(content[:4]) {
	case "II*\x00", "MM\x00*", "II+\x00", "MM\x00+":
		return true
	}
	switch binary.LittleEndian.Uint32(content[:4]) {
	case 12, 40, 52, 56, 64, 108, 124:
		return true // Windows DIB header sizes
	}
	return false
}

func imageDecodeError(ctx context.Context, err error) error {
	if canceled := ctx.Err(); canceled != nil {
		return canceled
	}
	return &Error{Code: "invalid_image", Cause: err}
}
func (limits ImageLimits) dimensions(width, height int) bool {
	return width > 0 && height > 0 && width <= limits.MaxWidth && height <= limits.MaxHeight && int64(width)*int64(height) <= limits.MaxPixels
}
