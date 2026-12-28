.PHONY: verify
verify:
	shasum -a 256 -c ruby_wasm2go.sha256
