<!-- markdownlint-disable MD013 MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-middleware?sort=semver)](https://github.com/aileron-projects/go-middleware/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-middleware.svg)](https://pkg.go.dev/github.com/aileron-projects/go-middleware)
[![Test](https://github.com/aileron-projects/go-middleware/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-middleware/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-middleware)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-middleware)

</div>

# go-middleware

**Server-side and client-side middleware chaining library for Go.**

## Features

- Middleware chains for `http.Handler` (server) and `http.RoundTripper` (client) with the same API
- A chain is a plain slice and a middleware itself, so chains can be nested
- Append, prepend, insert at an index, or interleave middlewares across the chain
- No dependencies other than the standard library (except in tests)

## Installation

```sh
go get github.com/aileron-projects/go-middleware
```

Requires Go 1.26 or later (see [go.mod](./go.mod)).

## Quick start

### Server-side

```go
// logging is a server-side middleware.
func logging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Println(r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

func main() {
    hello := func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("hello"))
    }

    chain := middleware.ServerMiddlewareChain{}.AppendFunc(logging)
    handler := chain.TerminateFunc(hello)
    log.Fatal(http.ListenAndServe(":8080", handler))
}
```

### Client-side

```go
// userAgent is a client-side middleware.
func userAgent(next http.RoundTripper) http.RoundTripper {
    return middleware.RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
        r = r.Clone(r.Context()) // RoundTrippers should not modify the original request.
        r.Header.Set("User-Agent", "my-client")
        return next.RoundTrip(r)
    })
}

func main() {
    chain := middleware.ClientMiddlewareChain{}.AppendFunc(userAgent)
    client := &http.Client{Transport: chain.Terminate(http.DefaultTransport)}
    resp, err := client.Get("https://example.com/")
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
}
```

Without building a chain, `middleware.NewHandler(h, ms...)` and
`middleware.NewRoundTripper(rt, ms...)` wrap a handler or round tripper directly.

## Middleware types

```go
type ServerMiddleware interface {
    ServerMiddleware(next http.Handler) http.Handler
}

type ClientMiddleware interface {
    ClientMiddleware(next http.RoundTripper) http.RoundTripper
}
```

`ServerMiddlewareFunc` and `ClientMiddlewareFunc` adapt ordinary functions to these interfaces,
and `HandlerFunc` and `RoundTripperFunc` adapt functions to `http.Handler` and `http.RoundTripper`.

## Execution order

Middlewares run in chain order: the first one is the outermost.

```txt
chain [A, B] + handler H

request  --> A --> B --> H
response <-- A <-- B <-- H
```

## Building chains

`ServerMiddlewareChain` and `ClientMiddlewareChain` provide the same methods.
Each has a `...Func` variant that takes plain functions (e.g. `AppendFunc`).

| Method                 | Effect                                                   |
| :--------------------- | :------------------------------------------------------- |
| `Append`               | Add to the end of the chain                              |
| `Prepend`              | Add to the front of the chain                            |
| `InsertAt(index, ...)` | Insert at the index (clamped to the chain range)         |
| `InsertBeforeAll`      | Insert before each middleware                            |
| `InsertAfterAll`       | Insert after each middleware                             |
| `InsertAll`            | Insert before and after each middleware                  |
| `Terminate`            | Wrap the final handler or round tripper with the chain   |

Methods always return a new chain and never modify the receiver or the argument slices,
so assign the result:

```go
chain = chain.AppendFunc(logging)
```

Unlike the built-in `append`, a result never shares its underlying array with the receiver,
so multiple chains can be safely derived from one base chain:

```go
base := middleware.ServerMiddlewareChain{}.AppendFunc(logging)
api := base.AppendFunc(auth)
web := base.AppendFunc(session) // Does not affect api.
```

## Docs & Examples

- [GoDoc](https://pkg.go.dev/github.com/aileron-projects/go-middleware)
- [examples/server-middleware/](./examples/server-middleware/): server-side chain with logging and timeout
- [examples/client-middleware/](./examples/client-middleware/): client-side chain with logging and a User-Agent header

## References

- [justinas/alice](https://github.com/justinas/alice)
- [pkgsite internal/middleware](https://pkg.go.dev/golang.org/x/pkgsite/internal/middleware)
- [Go Wiki: LearnServerProgramming](https://go.dev/wiki/LearnServerProgramming)

## License

[Apache License 2.0](./LICENSE)
