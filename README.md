# grokaiimagegenerator-net-go

Go metadata and integration helper module for [grokaiimagegenerator.net](https://grokaiimagegenerator.net).

This module gives Go scripts, content automation jobs, indexing utilities, and future SDK code a stable import path for Grok AI Image Generator. It exposes the canonical website URL, documentation URL, source repository, local repository path, MDX content path, and Next.js app path used by the project.

## Website focus

Grok AI Image Generator focuses on Grok-style AI image generation, visual generation pages, and publishing workflows. This first release intentionally publishes a lightweight metadata layer that can grow into a fuller API client later.

## Installation

```bash
go get github.com/youram470-art/grokaiimagegenerator-net-go@v0.1.0
```

## Quick start

```go
package main

import (
    "fmt"

    site "github.com/youram470-art/grokaiimagegenerator-net-go"
)

func main() {
    fmt.Println(site.Hello())
    fmt.Println(site.Homepage)
    fmt.Printf("%+v\n", site.GetSiteInfo())
}
```

## Links

- Website: https://grokaiimagegenerator.net
- Documentation: https://grokaiimagegenerator.net/docs
- Source: https://github.com/youram470-art/grokaiimagegenerator-net-go
- pkg.go.dev: https://pkg.go.dev/github.com/youram470-art/grokaiimagegenerator-net-go

## License

MIT
