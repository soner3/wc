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
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soner3/wc/config"
)

const TESTDATA_DIR = "./testdata"

func Test_InitFlags(t *testing.T) {
	initFlags()

	if cfg.Path != "." {
		t.Errorf("expected %s, but got %s", ".", cfg.Path)

	}

	if cfg.Split != "line" {
		t.Errorf("expected %s, but got %s", "line", cfg.Split)

	}

	flag.Set("path", "/path/to/dir")
	if cfg.Path != "/path/to/dir" {
		t.Errorf("expected %s, but got %s", "/path/to/dir", cfg.Path)

	}

	flag.Set("p", "/path/to/d")
	if cfg.Path != "/path/to/d" {
		t.Errorf("expected %s, but got %s", "/path/to/d", cfg.Path)

	}

	flag.Set("split", "word")
	if cfg.Split != "word" {
		t.Errorf("expected %s, but got %s", "word", cfg.Split)

	}

	flag.Set("s", "byte")
	if cfg.Split != "byte" {
		t.Errorf("expected %s, but got %s", "byte", cfg.Split)

	}

}

func Test_Count(t *testing.T) {
	expCount := 3
	f, err := os.Open(filepath.Join(TESTDATA_DIR, "text.txt"))
	if err != nil {
		t.Fatalf("failed to open file: %v", err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)
	result := count(scanner)

	if expCount != int(result) {
		t.Errorf("expected %d, but got %d", expCount, result)
	}

}

func Test_ScanFile(t *testing.T) {
	testData := []struct {
		name     string
		file     string
		splitter string
		expCount uint64
		expErr   error
	}{
		{"File not found", "notfound.txt", "word", 0, ErrFile},
		{"Bytes", filepath.Join(TESTDATA_DIR, "text.txt"), "byte", 20, nil},
		{"Characters", filepath.Join(TESTDATA_DIR, "text.txt"), "character", 20, nil},
		{"Words", filepath.Join(TESTDATA_DIR, "text.txt"), "word", 6, nil},
		{"Lines", filepath.Join(TESTDATA_DIR, "text.txt"), "line", 3, nil},
	}

	for _, td := range testData {
		t.Run(td.name, func(t *testing.T) {
			cfg.Split = td.splitter

			count, err := scanFile(td.file)

			if td.expErr != nil {
				if !errors.Is(err, td.expErr) {
					t.Errorf("expected error %q, but got %q", td.expErr, err)
					return
				}

			}

			if count != td.expCount {
				t.Errorf("expected %d, but got %d", td.expCount, count)
			}

		})

	}

}

func Test_WalkDir(t *testing.T) {
	testData := []struct {
		name     string
		dir      string
		expCount uint64
		expErr   error
	}{
		{"Directory not found", "notfound", 0, ErrFile},
		{"Found", TESTDATA_DIR, 9, nil},
	}

	for _, td := range testData {
		t.Run(td.name, func(t *testing.T) {
			count, err := walkDir(td.dir)

			if td.expErr != nil {
				if !errors.Is(err, td.expErr) {
					t.Errorf("expected error %q, but got %q", td.expErr, err)
					return
				}

			}

			if count != td.expCount {
				t.Errorf("expected %d, but got %d", td.expCount, count)
			}
		})

	}

}

func Test_ScanAction(t *testing.T) {
	var buf bytes.Buffer
	testData := []struct {
		name     string
		cfg      *config.Config
		contains string
	}{
		{"Success", &config.Config{Path: TESTDATA_DIR, Split: "word"}, "words counted: 18"},
		{"Error File", &config.Config{Path: "/custom/path", Split: "word"}, "file error"},
		{"Error Flag", &config.Config{Path: "", Split: "word"}, "invalid flag"},
	}

	for _, td := range testData {
		t.Run(td.name, func(t *testing.T) {
			cfg = td.cfg
			scanAction(&buf)
			if !strings.Contains(buf.String(), td.contains) {
				t.Errorf("expected output to contain %q, but got %q", td.contains, buf.String())
			}
		})
	}
}
