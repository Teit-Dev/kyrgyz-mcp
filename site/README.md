# kyrgyz-mcp.teit.dev

The page about Kyrgyz MCP in six languages. Texts are in `content.mjs` (Russian is the original), the look is in `style.css`. The demo is the Go code of this repository compiled to WebAssembly: it runs in the visitor's browser and sends nothing.

```sh
node site/build.mjs                    # writes site/dist
PACKAGES=dist/data node site/build.mjs # with data packages from a local folder
```

It needs Node 20 or newer and Go. There are no other dependencies.

Cloudflare Pages settings: root directory empty, build command `node site/build.mjs`, output directory `site/dist`, variable `GO_VERSION` = the `toolchain` version from `go.mod` without `go`.

`static/og/*.jpg` are the pictures for links, 1200×627. Inter is licensed under the SIL Open Font License (`static/fonts/OFL.txt`).
