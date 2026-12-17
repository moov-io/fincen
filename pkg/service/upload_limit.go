// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package service

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// DefaultMaxUploadBytes is the default maximum size, in bytes, of a request
// body on the /validator and /reformat endpoints (32 MiB).
const DefaultMaxUploadBytes int64 = 32 << 20

// MaxUploadBytesEnv is the environment variable that sets the maximum size,
// in bytes, of a request body on /validator and /reformat. It overrides
// the Fincen.Uploads.MaxBytes config value.
const MaxUploadBytesEnv = "FINCEN_MAX_UPLOAD_BYTES"

// UploadConfig holds the limits for the files that clients send to the server.
type UploadConfig struct {
	// MaxBytes is the maximum size, in bytes, of a request body on /validator
	// and /reformat. When it is 0, the server uses DefaultMaxUploadBytes.
	MaxBytes int64
}

// MaxUploadBytes returns the maximum size, in bytes, of a request body on
// /validator and /reformat. The FINCEN_MAX_UPLOAD_BYTES environment variable
// has priority over the Uploads.MaxBytes config value. When neither is set,
// it returns DefaultMaxUploadBytes.
func (c *Config) MaxUploadBytes() (int64, error) {
	if value, ok := os.LookupEnv(MaxUploadBytesEnv); ok && strings.TrimSpace(value) != "" {
		n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("%s must be a positive number of bytes: %q", MaxUploadBytesEnv, value)
		}
		return n, nil
	}

	if c == nil || c.Uploads.MaxBytes == 0 {
		return DefaultMaxUploadBytes, nil
	}
	if c.Uploads.MaxBytes < 0 {
		return 0, fmt.Errorf("Uploads.MaxBytes must be a positive number of bytes: %d", c.Uploads.MaxBytes)
	}
	return c.Uploads.MaxBytes, nil
}
