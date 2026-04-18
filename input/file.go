package input

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Line struct {
	Source string
	Number int
	Text   string
}

type source struct {
	Path   string
	Reader io.ReadCloser
}

type sourceReadCloser struct {
	io.Reader
	closeFn func() error
}

func (s *sourceReadCloser) Close() error {
	if s.closeFn != nil {
		return s.closeFn()
	}
	return nil
}

// OpenSource opens a file path and returns a streaming reader.
// If the file is gzipped, it transparently decompresses it.
func openSource(path string) (*source, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}

	if isGzipPath(path) {
		gzr, err := gzip.NewReader(f)
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("open gzip reader for %q: %w", path, err)
		}

		reader := sourceReadCloser{
			Reader: gzr,
			closeFn: func() error {
				err := gzr.Close()
				fileCloseErr := f.Close()
				if err != nil {
					return err
				}
				return fileCloseErr
			},
		}

		return &source{
			Path:   path,
			Reader: &reader,
		}, nil

	}

	return &source{
		Path:   path,
		Reader: f,
	}, nil

}

func isGzipPath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".gz")
}

// ReadLines streams lines from a reader without loading the whole file.
func readLines(r io.Reader, source string, handle func(Line) error) error {
	scanner := bufio.NewScanner(r)

	const maxCapacity = 10 * 1024 * 1024
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, maxCapacity)

	lineNo := 0
	for scanner.Scan() {
		lineNo++

		if err := handle(Line{
			Source: source,
			Number: lineNo,
			Text:   scanner.Text(),
		}); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan lines: %w", err)
	}

	return nil
}
