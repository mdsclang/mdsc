# mdsc

Zero-dependency Go 1.24 compiler that turns structured `.mds` source files into clean, deterministic Markdown (`.md`).

## Usage

```bash
go build -o bin/mdsc ./cmd/mdsc

# Compile .mds to .md
./bin/mdsc build examples/README.mds -o README.md

# Verify generated file is up to date (CI mode)
./bin/mdsc build examples/README.mds -o README.md --check
```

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
