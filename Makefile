.PHONY: verify verify-release build

verify: verify-release

verify-release:
	@if test -e .git; then \
		cut -c 67- ruby_wasm2go.sha256 | tr '\n' '\0' | xargs -0 git ls-files --error-unmatch -- >/dev/null; \
	fi
	shasum -a 256 -c ruby_wasm2go.sha256
	grep -Fxq '//go:embed data.bin' wasm2go.go
	test ! -e data.bin.gz

build:
	go build ./...
