# PDF Full-Text Search (pdf-fts)

A fast, lightweight command-line tool to index and search the text content of
PDF files on a per-page basis. Uses SQLite FTS for fast queries and displays
page-specific results in an interactive TUI or via standard terminal output.

https://github.com/user-attachments/assets/ef317664-ed2d-4a50-89f4-3bf9f679c2c4

## Features

-   Extracts and stores text from each PDF page

-   Full-text search with SQLite FTS5

-   Command-line commands:

    -   `scan`: index or update PDFs (with force re-scan option)

    -   `search`: run ad-hoc queries with configurable result limits

    -   `interactive` (alias `i`): interactive real-time search TUI

    -   `rebuild-fts`: rebuild the full-text search index

-   Automatic skipping of unchanged files (uses SHA256 hashes)

-   Cross-platform Go implementation

-   Built with SQLite FTS5 and MuPDF for robust PDF text extraction

## Installation

Install from source with Go 1.26 or later, Make, and a C compiler.

```sh
git clone https://github.com/aziis98/go-pdf-fts.git
cd go-pdf-fts
make install
```

`make install` writes `pdf-fts` to `GOBIN`, or to `$(go env GOPATH)/bin` if
`GOBIN` is unset. Add that directory to your `PATH` to run the examples below.

If you prefer to run Go directly, use the same build tag as `make install`.

```sh
CGO_ENABLED=1 go install -tags sqlite_fts5 ./cmd/pdf-fts
```

A plain `go install` omits the FTS5 module and fails when the app opens its search
database.

For a local build, run `make build` and use `./bin/pdf-fts` from the repository
root.

## Usage

### Indexing PDFs

Index your PDF library (scans current directory if no path specified):

```sh
pdf-fts scan /path/to/pdfs
```

Force re-scan of all PDFs (ignores unchanged file detection):

```sh
pdf-fts scan /path/to/pdfs --force
```

### Searching

Search for up to 10 matching pages:

```sh
pdf-fts search "query term" --limit 10
```

The default limit is five pages. Results are grouped by PDF, so the number of
files displayed can be smaller than the page limit.

### Interactive Search

Start a compact search in your current terminal screen:

```sh
pdf-fts interactive
```

The inline view uses about 75% of the terminal height and places the strongest
matches just above the search bar at the bottom. Use the arrow keys or Page Up
and Page Down to scroll, and Esc to quit. For longer, wrapped excerpts and a
search bar at the top, run `pdf-fts interactive --fullscreen`. Both modes list indexed
files when the query is empty.

### Maintenance

Rebuild the full-text search index (useful for performance optimization):

```sh
pdf-fts rebuild-fts
```

### Global Options

Enable verbose logging for any command:

```sh
pdf-fts scan /path/to/pdfs --verbose
```

## How It Works

1. **Scanning**: The tool extracts text from each PDF page using MuPDF and
   stores it in a SQLite database
2. **Indexing**: SQLite FTS5 creates a full-text search index for fast queries
3. **Change Detection**: Files are hashed (SHA256) to skip re-processing
   unchanged PDFs
4. **Searching**: Queries use SQLite FTS5 for fast, ranked results with context
   snippets

## Database

The CLI looks for `fts.db` in the current directory and then walks up its parent
directories, using the nearest match. If no database exists, `scan` creates one
in the current directory, even when you pass a different directory to scan.
Run searches from the directory containing your index or one of its
subdirectories.

The database stores PDF metadata and hashes, extracted text per page, and the
FTS5 search index.

## Requirements

-   Go 1.26+, Make, and a C compiler for the source quickstart

-   SQLite with FTS5 support (included in build)

-   MuPDF libraries (bundled in dependencies)

## Examples

### Basic Workflow

```sh
# Create or update the index from your PDF library
cd ~/Documents/papers
pdf-fts scan

# Search for specific terms
pdf-fts search "machine learning" --limit 10

# Use interactive mode for exploratory search
pdf-fts interactive
```

### Advanced Usage

```sh
# Force re-scan with verbose output
pdf-fts scan ~/Documents --force --verbose

# Rebuild index if needed
pdf-fts rebuild-fts --verbose
```

## Project Structure

-   `cmd/pdf-fts/` - Command-line interface implementation

-   `internal/database/` - SQLite database and FTS operations

-   `internal/pdf/` - PDF text extraction using MuPDF

-   `internal/ui/` - Interactive terminal UI components

-   `scripts/` - Utility scripts for development and testing
