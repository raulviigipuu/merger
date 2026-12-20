package core

import (
	"bytes"
	"io"
	"os"
	"unicode/utf8"
)

const maxReadBytes = 1024

// IsTextFile checks if the file appears to be textual (UTF-8, no nulls, few control chars).
func IsTextFile(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	buf := make([]byte, maxReadBytes)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return false, err
	}
	buf = buf[:n]

	// Null byte check (likely binary)
	if bytes.Contains(buf, []byte{0}) {
		return false, nil
	}

	// If we stopped at the sample buffer boundary, a valid multi-byte UTF-8 rune
	// may be cut in half; trim only an incomplete trailing sequence before validating.
	if n == maxReadBytes {
		buf = trimIncompleteTrailingUTF8(buf)
	}

	// UTF-8 check
	if !utf8.Valid(buf) {
		return false, nil
	}

	// Control character ratio check (excluding \t, \n, \r)
	controlCount := 0
	for _, b := range buf {
		if b < 32 && b != 9 && b != 10 && b != 13 {
			controlCount++
		}
	}
	if len(buf) > 0 && float64(controlCount)/float64(len(buf)) > 0.3 {
		return false, nil
	}

	return true, nil
}

// trimIncompleteTrailingUTF8 removes an incomplete multi-byte UTF-8 rune split
// at the end of a fixed-size read buffer (up to 3 bytes).
func trimIncompleteTrailingUTF8(buf []byte) []byte {
	n := len(buf)
	if n == 0 || buf[n-1] < 0x80 {
		return buf
	}

	// Walk back over at most 3 trailing bytes to find a UTF-8 leading byte.
	for i := 1; i <= 3 && i <= n; i++ {
		b := buf[n-i]
		// Continuation byte (10xxxxxx): keep walking back.
		if b&0xC0 == 0x80 {
			continue
		}
		// Found a leading byte: check expected rune length.
		var expected int
		switch {
		case b&0xE0 == 0xC0:
			expected = 2
		case b&0xF0 == 0xE0:
			expected = 3
		case b&0xF8 == 0xF0:
			expected = 4
		default:
			return buf
		}
		if i < expected {
			return buf[:n-i]
		}
		return buf
	}
	return buf
}
