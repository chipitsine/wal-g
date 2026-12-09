package internal

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestWrapExtractionErrorDistinguishesDownloadFailures(t *testing.T) {
	_, err := downloadErrorReader{brokenReader{}}.Read(make([]byte, 1))
	err = fmt.Errorf("copy failed: %w", err)
	require.ErrorContains(t, wrapExtractionError(err, "part_001"), "Download error in part_001")
	require.ErrorIs(t, wrapExtractionError(err, "part_001"), io.ErrUnexpectedEOF)

	err = errors.New("chmod failed")
	require.ErrorContains(t, wrapExtractionError(err, "part_001"), "Extraction error in part_001")
}

func TestDownloadErrorReaderKeepsEOF(t *testing.T) {
	_, err := downloadErrorReader{strings.NewReader("")}.Read(make([]byte, 1))
	require.Equal(t, io.EOF, err)
}
