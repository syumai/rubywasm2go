# Redistribution of ruby-wasm

Run `sh package.sh` from a clean checkout to package the standard Wasm modules, JavaScript adapters and standard library
with these files. The archive is written to `build/ruby-wasm.tar.gz`.

Ship `LICENSE`, `LICENSE-RUBY`, `LICENSE-BSDL`, `LICENSE.wasmify`,
`DISTRIBUTION.md`, `extensions.lock` and the complete `licenses/` directory
with the distributed artifacts. Alternatively, ship the reviewed output of
`python3 notices.py --strict` from the corresponding checkout or use
`python3 notices.py /tmp/ruby-app/current --strict` for a custom build.

For browser or Worker downloads, make the same
notices available to the recipient with the download. Preserve the upstream
copyright notices, conditions, disclaimers and applicable NOTICE files.

The project's original code is under the MIT license in LICENSE. Wasmify
is MIT (LICENSE.wasmify). The following terms also matter for ruby.wasm,
ruby-worker.wasm, ruby-stdlib.zip and runtimes translated into other languages.

* CRuby 4.1.0 permits a choice of 2-clause BSD or the Ruby terms. This
  distribution uses the BSD option where available. Include licenses/BSDL
  in binary documentation or accompanying materials. Keep COPYING,
  COPYING.ja and LEGAL, which identifies files with separate terms. The
  GPL text accompanies Ruby's notices. Its presence alone does not determine
  the license of the whole runtime. Check the actual files and exceptions.
  This build patches CRuby for WASI, registers static extensions and transforms
  the reactor for execution. The Worker build also adds metering.
* DBM 1.1.0 uses the SDBM 1.0.0 backend with WASI access flag adapters.
  Include licenses/dbm/NOTICE and both upstream license texts in
  licenses/dbm and licenses/sdbm.
* See licenses/bigdecimal, prism, libyaml (0.2.5), zlib (1.3.1), sqlite3
  and msgpack. The [SQLite engine](https://www.sqlite.org/copyright.html)
  is public domain. The sqlite3 Ruby binding carries a BSD notice. The
  standard build uses sqlite3 2.12.0 and msgpack 1.8.8. MessagePack for Ruby
  is Copyright (c) 2008-2015 Sadayuki Furuhashi, Apache-2.0. Retain the
  license and relevant attribution, pass on applicable NOTICE content and
  mark changed files when modifying Apache-licensed sources.
* The standard build also links bcrypt 3.1.22 and Racc 1.8.1. Include
  licenses/native/bcrypt-3.1.22/COPYING and the COPYING and BSDL files
  in licenses/native/racc-1.8.1. Custom builds carry notices for the
  versions selected by their lockfile.
* licenses/wasi records the WASI SDK 31 runtime provenance, including
  [wasi-libc](https://github.com/WebAssembly/wasi-libc/tree/2fc32bc81b9f)
  and LLVM. Consult its component-specific notices for linked runtime code.
  When bundling @sandbox-engines/core 0.2.1, include its MIT notice in
  licenses/sandbox-engines-core.

## Application builds

Use the notices next to the exact reactor you ship. The build copies
extensions.lock under licenses/ and collects top-level license and notice
files from the corresponding source trees under licenses/native/. Standard
notices can include superseded components. Use extensions.lock for the
actual selected source versions and digests. Inspect REVIEW.txt entries,
nested and vendored libraries, inline copyright notices and any patches
separately. Supply missing terms and any required corresponding source.
Also review Ruby libraries and application data loaded separately. A lockfile
or automated scan cannot establish clearance for a specific release.

For date 3.4.1, the gem README identifies BSD-2-Clause. The archive omits
the license file, so the build supplies the matching [upstream BSDL](https://github.com/ruby/date/blob/v3.4.1/BSDL).
