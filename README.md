## Word Counter (wc)

A simple command-line tool for counting bytes, characters, words, or lines in files and directories.

### Features

- Recursively counts in all files of a directory
- Supports different modes: byte, character, word, line
- Easy configuration via flags

### Installation

```bash
git clone https://github.com/soner3/wc.git
cd wc
go build -o wc ./cmd
```

### Usage

```bash
./wc -p <path> -s <mode>
```

**Parameters:**

- `-p`, `--path`: Path to the directory (default: current directory)
- `-s`, `--split`: Counting mode (`byte`, `character`, `word`, `line`)

**Examples:**

```bash
# Count words in all files in a directory
./wc -p ./testdata -s word

# Count lines in a file
./wc -p ./testdata -s line

# Count bytes in all files
./wc -p ./testdata -s byte
```

### Tests

```bash
cd cmd
go test -v
```

### License

MIT
