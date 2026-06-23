# pdf2img

A simple CLI tool to convert PDF pages into PNG images.

## Prerequisites

This tool relies on `pdftoppm` (part of the `poppler` package) to perform the conversion.

### Installation

**macOS (using Homebrew):**
```bash
brew install poppler
```

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install poppler-utils
```

## Features

- Convert all pages of a PDF file to PNG images.
- Automatically creates an output directory named after the PDF file.
- Supports specifying a specific PDF path via command-line flags.

## Usage

### Basic Usage

Run the command in a directory containing PDF files. It will automatically pick the first PDF it finds.

```bash
go run main.go
```

### Specify a PDF File

Use the `-p` or `--path` flag to specify the target PDF file.

```bash
go run main.go -p /path/to/your/document.pdf
```

### Output Structure

If you convert `example.pdf`, the tool will create a directory named `example/` and save images as:
- `example/page-1.png`
- `example/page-2.png`
- ...
