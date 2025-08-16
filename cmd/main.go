/*
Copyright © 2025 Soner Astan <sonerastan@icloud.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/soner3/wc/config"
)

// ErrFile is returned when a file error occurs
var (
	ErrFile = errors.New("file error")
)

// cfg is the configuration for the wc command
var cfg = config.NewConfig()

func main() {
	initFlags()
	scanAction(os.Stdout)
}

// initFlags initialises the flags for the config struct
func initFlags() {
	flag.StringVar(&cfg.Path, "path", cfg.Path, "Path to the directory in which to count bytes, characters, words or lines in all files (recursively) depending on --split")
	flag.StringVar(&cfg.Path, "p", cfg.Path, "Path to the directory in which to count bytes, characters, words or lines in all files (recursively) depending on --split")

	flag.StringVar(&cfg.Split, "split", cfg.Split, "The type of count to perform: byte, character, word or line (default: line)")
	flag.StringVar(&cfg.Split, "s", cfg.Split, "The type of count to perform: byte, character, word or line (default: line)")
	flag.Parse()
}

// scanAction performs the scanning action based on the config
func scanAction(out io.Writer) {
	log.SetOutput(out)

	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(out, err)
		return
	}

	var count uint64 = 0

	c, err := walkDir(cfg.Path)
	if err != nil {
		fmt.Fprintln(out, err)
	}
	count = c

	fmt.Fprintf(out, "%ss counted: %d\n", cfg.Split, count)
}

// scanFile scans a file and returns the count of the specified split type
func scanFile(file string) (uint64, error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrFile, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	switch true {
	case strings.EqualFold(cfg.Split, "word"):
		scanner.Split(bufio.ScanWords)
	case strings.EqualFold(cfg.Split, "byte"):
		scanner.Split(bufio.ScanBytes)
	case strings.EqualFold(cfg.Split, "character"):
		scanner.Split(bufio.ScanRunes)
	default:
		break
	}

	log.Printf("reading file: %s\n", f.Name())
	return count(scanner), nil
}

// walkDir walks a directory and returns the count of the specified split type
func walkDir(dir string) (uint64, error) {
	var count uint64 = 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("%w: %w", ErrFile, err)
		}

		if d.IsDir() {
			return nil
		}

		c, err := scanFile(path)

		count += c

		return err
	})

	return count, err
}

// count counts the number of tokens in the scanner based on the split type
func count(scanner *bufio.Scanner) uint64 {
	var c uint64 = 0
	for scanner.Scan() {
		c++
	}
	return c
}
