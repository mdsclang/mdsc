# mdsc

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE) [![Release](https://img.shields.io/github/v/release/mdsclang/mdsc)](https://github.com/mdsclang/mdsc/releases)

## Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
  - [Editor Support](#editor-support)

## Overview

Zero-dependency Go 1.24 compiler that turns structured `.mds` source files
into clean, deterministic Markdown (`.md`).

## Quick Start

```bash
go build -o bin/mdsc ./cmd/mdsc
./bin/mdsc build examples/README.mds -o README.md
```

### Editor Support

Install `BrandonHimpfen.vscode-mdsc` from the VS Code Marketplace for
syntax highlighting, block folding, and `.mds` snippets.

<details>
<summary>Why use mdsc?</summary>

Raw Markdown is fragile for aligned tables, badges, TOCs, and shared
snippets across hundreds of repositories. `mdsc` keeps your source clean
and compiles to portable `.md`.

</details>
