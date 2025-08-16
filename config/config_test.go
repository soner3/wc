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
package config

import (
	"errors"
	"strings"
	"testing"
)

func Test_NewConfig(t *testing.T) {
	c := NewConfig()

	if !strings.EqualFold(c.Path, ".") {
		t.Errorf("expected %s, but got %s", ".", c.Path)
	}

	if !strings.EqualFold(c.Split, "line") {
		t.Errorf("expected %s, but got %s", "line", c.Split)

	}
}

func Test_Validate(t *testing.T) {
	testData := []struct {
		name string
		c    Config
		exp  error
	}{
		{"Valid path", Config{Path: "file.txt", Split: "line"}, nil},
		{"Invalid path", Config{Path: "", Split: "line"}, ErrFlag},
		{"Invalid split", Config{Path: ".", Split: "invalid"}, ErrFlag},
	}

	for _, td := range testData {
		t.Run(td.name, func(t *testing.T) {
			err := td.c.Validate()
			if !errors.Is(err, td.exp) {
				t.Errorf("expected %v, but got %v", td.exp, err)
			}
		})
	}
}
