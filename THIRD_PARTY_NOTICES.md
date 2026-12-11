# Third-party notices

DevTote's source package is distributed under the MIT License in the root
`LICENSE` file. It contains original source, the embedded Markdown samples,
and DevTote's own interface drawings. It does not contain third-party source
code or third-party artwork.

Go dependencies are obtained separately by the Go toolchain and carry their
own notices in their upstream modules. They are not part of this source
package. The table below is an attribution and release reference, not a claim
that the dependencies are bundled here; it does not replace the upstream
notices when those dependencies are later redistributed.

The Go standard library is distributed under the Go BSD-style license. Go
toolchains include that license in their root `LICENSE` file. A binary or
vendored release must separately review and carry the notices required by
that distribution; the source-only scope does not settle that case.

| Dependency | Upstream license | Upstream reference |
| --- | --- | --- |
| [mygo](https://github.com/egoist/mygo) v0.11.1 | MIT | Copyright (c) 2026 MyGo contributors. |
| [purego](https://github.com/ebitengine/purego) v0.11.1 | Apache-2.0 | Native calls for mygo. |
| [go-text/typesetting](https://github.com/go-text/typesetting) v0.3.5 | Unlicense OR BSD-3-Clause | Copyright 2021 The go-text authors; the upstream text offers either license. |
| [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) v0.46.0 | BSD-3-Clause | Copyright 2009 The Go Authors. |
| [golang.org/x/text](https://pkg.go.dev/golang.org/x/text) v0.43.0 | BSD-3-Clause | Copyright 2009 The Go Authors. |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net) v0.59.0 | BSD-3-Clause | HTML parsing in mygo's Markdown and rich-text packages. |

## Programs not distributed with DevTote

`jq`, `curl`, `mmdc`, `plantuml`, and `qrencode` are optional, separately
installed programs. DevTote invokes them only through the relevant explicit
action and does not bundle them, Chromium, Java, or their dependencies.
Their own licenses and security updates remain the responsibility of their
distributor or the person installing them. DevTote's GitHub-style visual
implementation is original code and bundles no proprietary fonts or assets.
