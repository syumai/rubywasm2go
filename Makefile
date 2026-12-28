.PHONY: verify verify-release build

verify: verify-release

verify-release:
	shasum -a 256 -c ruby_wasm2go.sha256
	grep -Fxq '//go:embed data.bin' wasm2go.go
	test ! -e data.bin.gz

build:
	go build ./...
