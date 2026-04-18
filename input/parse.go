package input

import (
	"fmt"
	"io"
	"os"
)

func Parse(out io.Writer, paths []string, handle func(Line) error) error {
	for _, path := range paths {
		if path == "-" {
			fmt.Fprintln(out, "reading stdin")
			if err := readLines(os.Stdin, "stdin", handle); err != nil {
				return fmt.Errorf("read stdin: %w", err)
			}
			continue
		}

		if err := validatePath(path); err != nil {
			fmt.Fprintf(out, "validate %q: %v", path, err)
			continue
		}

		src, err := openSource(path)
		if err != nil {
			return err
		}

		fmt.Fprintf(out, "reading %s\n", path)

		readErr := readLines(src.Reader, path, handle)
		closeErr := src.Reader.Close()

		if readErr != nil {
			return fmt.Errorf("read %q: %w", path, readErr)
		}

		if closeErr != nil {
			return fmt.Errorf("close %q: %w", path, closeErr)
		}
	}

	return nil
}

func validatePath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("is a directory")
	}

	return nil
}
