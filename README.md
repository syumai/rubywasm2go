# rubywasm2go

This experimental branch uses [Memory64 CRuby](https://github.com/syumai/ruby-wasm/tree/8e0db9e53e67/experimental/wasm64) and the matching [go-ruby bridge](https://github.com/syumai/go-ruby/tree/wasm64-wasi). Its pointer ABI differs from the main branch. Include the additional [runtime notices](licenses/wasm64/).

[CRuby 4.1.0](https://github.com/ruby/ruby) compiled to WASI by
[ruby-wasm](https://github.com/syumai/ruby-wasm) and translated into Go
with [Wasmify](https://github.com/goccy/wasmify) and
[wasm2go](https://github.com/goccy/wasm2go). The layout follows
[perlwasm2go](https://github.com/goccy/perlwasm2go).

Use [go-ruby](https://github.com/syumai/go-ruby) for the Go API, standard
library, Rack adapter and gruby command. This low-level module only supplies
the generated interpreter, its initial memory image and runtime support.

## Generated files

Like perlwasm2go, this module keeps wasm2go’s `data.bin` beside
`wasm2go.go`. It contains the initial bytes for CRuby’s linear memory.
Go embeds it at build time with `//go:embed`. Each interpreter copies those
bytes into its own memory. No separate data file is needed at runtime.

The `base/` package provides runtime support. The numbered `p*/` packages
split the translated functions into smaller Go compilation units.

## Verification

Use Go 1.27.5 or newer. Run `make build` to compile all packages and `make verify` to check the generated sources and license files against
[ruby_wasm2go.sha256](ruby_wasm2go.sha256). [ruby.sha256](ruby.sha256)
identifies the input reactor. The manifest checks file integrity and does
not constitute a signed build attestation.

Regenerate from the matching SDK with the [go-ruby development
instructions](https://github.com/syumai/go-ruby/blob/main/docs/development.md).
Do not edit generated Go files manually.

## License

The translated CRuby code retains its upstream terms. [LICENSE](LICENSE)
explains the choice between the [Ruby License](LICENSE-RUBY) and
[BSD-2-Clause](LICENSE-BSDL). Both files are copied verbatim from CRuby.
Keep [third-party notices](licenses/), [Wasmify](LICENSE.wasmify),
[wasm2go](LICENSE.wasm2go) and [project](LICENSE-MIT) notices with the
corresponding code. See [distribution guidance](DISTRIBUTION.md) for
binary distribution and separately licensed components.
