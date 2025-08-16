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
	"fmt"
	"strings"
)

// config errors
var (
	ErrFlag = errors.New("invalid flags")
)

// application config struct holds
type Config struct {
	Path  string
	Split string
}

// newConfig returns a reference to the default config
func NewConfig() *Config {
	return &Config{
		Path:  ".",
		Split: "line",
	}

}

// validate validates the config structs attributes
func (c *Config) Validate() error {

	if strings.EqualFold(c.Path, "") {
		return fmt.Errorf("%w: path must not be empty", ErrFlag)
	}

	if !strings.EqualFold(c.Split, "word") && !strings.EqualFold(c.Split, "line") && !strings.EqualFold(c.Split, "byte") && !strings.EqualFold(c.Split, "character") {
		return fmt.Errorf("%w: byte, character, word and line are the only supported splitter", ErrFlag)
	}

	return nil
}
