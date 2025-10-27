# InstaText

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue.svg)

A command-line utility that adds Instagram-style watermarks to your images.

## Description

InstaText automatically overlays text and the Instagram logo in the bottom-right corner of your images with a stylish shadow effect. Perfect for batch processing photos before posting to social media.

## Features

- Beautiful text overlay with shadow effect
- Automatic Instagram logo placement
- Batch processing support
- Embedded fonts and resources (no external dependencies)
- Smart text extraction from filenames using `=` delimiter

## Usage

```bash
./InstaText <image1.jpg> [image2.jpg] [image3.jpg] ...
```

### Examples

**Basic usage** - uses filename as text:

```bash
./InstaText sunset.jpg
```

Creates `!sunset.jpg` with "sunset" text watermark.

**Custom text** - uses text before `=` symbol:

```bash
./InstaText @myusername=vacation.jpg
```

Creates `!@myusername=vacation.jpg` with "@myusername" as watermark text.

**Batch processing:**

```bash
./InstaText *.jpg
```

## Installation

```bash
git clone https://github.com/yourusername/InstaText.git
cd InstaText
go build
```

Requires Go 1.16+

## License

MIT
