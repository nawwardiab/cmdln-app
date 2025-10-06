# cmdln-app

A simple Go **command-line utility** that inspects a file or directory.
If given a **file**, it displays file information (size, mode, modification time).
If given a **directory**, it lists its contents.
Supports a `-r` flag to **recursively** display subdirectories.

---

## Features

- Display file stats (name, size, mode, modified time).
- List directory contents.
- Recursive directory traversal using the `-r` switch.
- Clear indentation for nested folders.
- Simple modular structure using a `utils` package.

---

## Example Usage

```bash
# Show help
go run main.go

# Display info for a single file
go run main.go /home/user/document.txt

# Display contents of a directory
go run main.go /home/user/projects

# Display directory contents recursively
go run main.go -r /home/user/projects
```

---

## Project Structure

```
.
├── main.go              # Entry point for the CLI
└── utils/
    ├── dir_utils.go     # Directory reading and recursive listing
    └── file_utils.go    # File info display helpers
```

---

## How It Works

1. The program uses Go’s `flag` package to parse the optional `-r` flag.
2. It checks if the provided path exists using `os.Stat()`.
3. If it’s a **file**, it calls `utils.GetFileInfo()`.
4. If it’s a **directory**, it calls `utils.GetFilesInDir()`, optionally recursively.
5. Indentation increases per recursion level for clarity.

---

## Requirements

- Go 1.21 or later
- Linux, macOS, or Windows terminal

---

## Setup & Run

### 1. Clone and build

```bash
git clone https://github.com/nawwardiab/cmdln-app.git
cd cmdln-app
go build -o cmdln-app
```

### 2. Run

```bash
./cmdln-app /path/to/file_or_dir
./cmdln-app -r /path/to/directory
```

---

## Sample Output

**File:**

```
File information:
Name: notes.txt
Size: 1240
Mode: -rw-r--r--
ModTime: 2025-10-06 10:32:00 +0200
```

**Directory (recursive):**

```
Files in Directory ./test
  file1.txt
  subdir/
    file2.txt
```

---

## Future Improvements

- Add colorized output for files vs. directories.
- Add flags for filtering or sorting results.
- Support JSON output format for scripting use.

---

## License

MIT License. See [LICENSE](./LICENSE).
