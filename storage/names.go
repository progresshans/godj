package storage

import (
	"io"
	"math"

	"github.com/progresshans/godj/storage/internal/portable"
)

const stagingDirectory = portable.StagingDirectory
const MaximumNameLength = portable.MaximumNameLength

type Limits struct {
	MaxFileBytes               int64
	MaxNameLength, MaxAttempts int
}

func DefaultLimits() Limits {
	return Limits{MaxFileBytes: 32 << 20, MaxNameLength: MaximumNameLength, MaxAttempts: 64}
}

// Resolve returns the effective limits for a save without changing the backend
// configuration. An empty SaveOptions validates the backend defaults alone.
func (l Limits) Resolve(options SaveOptions) (Limits, error) {
	defaults := DefaultLimits()
	if l.MaxFileBytes == 0 {
		l.MaxFileBytes = defaults.MaxFileBytes
	}
	if l.MaxNameLength == 0 {
		l.MaxNameLength = defaults.MaxNameLength
	}
	if l.MaxAttempts == 0 {
		l.MaxAttempts = defaults.MaxAttempts
	}
	if l.MaxFileBytes < 1 || l.MaxFileBytes == math.MaxInt64 || l.MaxNameLength < 1 || l.MaxNameLength > MaximumNameLength || l.MaxAttempts < 1 || l.MaxAttempts > 1024 {
		return Limits{}, &Error{Code: "invalid_limits", Outcome: NotPublished}
	}
	if options.MaxLength < 0 {
		return Limits{}, &Error{Code: "invalid_name_limit", Outcome: NotPublished}
	}
	if options.MaxLength > 0 {
		l.MaxNameLength = min(l.MaxNameLength, options.MaxLength)
	}
	return l, nil
}

func validateName(name string) error {
	if !portable.ValidName(name) {
		return &Error{Code: "invalid_name", Outcome: NotPublished}
	}
	return nil
}

func alternativeName(name string, limit int, random io.Reader) (string, error) {
	result, err := portable.AlternativeName(name, limit, 0, random)
	if err == portable.ErrNameTooLong {
		return "", &Error{Code: "name_too_long", Outcome: NotPublished}
	}
	if err != nil {
		return "", &Error{Code: "entropy_failed", Outcome: NotPublished, Cause: err}
	}
	if err := validateName(result); err != nil {
		return "", err
	}
	return result, nil
}
