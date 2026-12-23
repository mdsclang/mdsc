# mdsc

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24-00ADD8.svg)](https://go.dev/)
[![VS Code Marketplace](https://img.shields.io/badge/VS%20Code-Marketplace-007ACC.svg?logo=visualstudiocode)](https://marketplace.visualstudio.com/items?itemName=BrandonHimpfen.vscode-mdsc)

Zero-dependency Go 1.24 compiler that turns structured `.mds` source files into clean, deterministic Markdown (`.md`).

Documentation & examples: **[mdsclang.com](https://mdsclang.com)**

## Features

- **Structured blocks:** `doc`, `section`, `details`, `table`, `row`, `code`, `badges`, `include`, and `toc = auto`
- **Unquoted prose:** write paragraphs naturally with `|` lines instead of escaping strings
- **Deterministic output:** aligned, pipe-escaped tables and consistent formatting every build
- **CI drift detection:** fail builds with `--check` when generated `.md` files are out of sync
- **Zero lock-in:** compiles straight to plain, Git-friendly Markdown

## Usage

```bash
go build -o bin/mdsc ./cmd/mdsc

# Compile .mds to .md
./bin/mdsc build -o README.md examples/README.mds

# Verify generated file is up to date (CI mode)
./bin/mdsc build -o README.md examples/README.mds --check
```

## Editor Support

Install the **[mdsclang (.mds) VS Code extension](https://marketplace.visualstudio.com/items?itemName=BrandonHimpfen.vscode-mdsc)** for syntax highlighting, bracket folding, and snippets (`doc`, `section`, `table`, `code`, `details`, `badges`, `include`):

```text
ext install BrandonHimpfen.vscode-mdsc
```

Source: [mdsclang/vscode-mdsc](https://github.com/mdsclang/vscode-mdsc)

## Example `.mds`

```text
doc "paramc" {
  badges [pypi("paramc"), license("MIT"), github_release("mealadev/paramc")]
  toc = auto

  section "Overview" {
    | Declarative airframe and parameter configuration compiler for UAVs.
    | Validates bounds and firmware compatibility in CI.
  }

  section "Installation" {
    code bash {
      pip install paramc
    }
  }

  section "Flags" {
    table ["Flag", "Description", "Default"] {
      row "--in",    "Input profile path",  "profile.yaml"
      row "--out",   "Output param file",   "out.param"
      row "--check", "Validate only (CI)",  "false"
    }
  }
}
```

## Testing

```bash
go test ./...
```

## License

MIT
