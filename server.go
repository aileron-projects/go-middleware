package middleware

import (
	"net/http"
	"slices"
)

var (
	_ ServerMiddleware = &ServerMiddlewareChain{}
	_ ServerMiddleware = ServerMiddlewareFunc(nil)
)

// NewHandler returns h wrapped with the server-side middlewares ms.
// The first middleware becomes the outermost.
func NewHandler(h http.Handler, ms ...ServerMiddleware) http.Handler {
	return ServerMiddlewareChain(ms).Terminate(h)
}

// ServerMiddlewareChain is the server-side middleware chain.
// A ServerMiddlewareChain is itself a [ServerMiddleware], so chains can be nested.
type ServerMiddlewareChain []ServerMiddleware

// ServerMiddleware implements [ServerMiddleware].
func (c ServerMiddlewareChain) ServerMiddleware(next http.Handler) http.Handler {
	return c.Terminate(next)
}

// Terminate wraps h with the middlewares in the chain and returns the result.
// The first middleware in the chain becomes the outermost.
func (c ServerMiddlewareChain) Terminate(h http.Handler) http.Handler {
	for _, m := range slices.Backward(c) {
		h = m.ServerMiddleware(h)
	}
	return h
}

// TerminateFunc is like [ServerMiddlewareChain.Terminate] but takes a function.
func (c ServerMiddlewareChain) TerminateFunc(h http.HandlerFunc) http.Handler {
	return c.Terminate(HandlerFunc(h))
}

// Append appends middlewares to the chain.
// Given middlewares are added to the end of the chain.
func (c ServerMiddlewareChain) Append(ms ...ServerMiddleware) ServerMiddlewareChain {
	return slices.Concat(c, ms)
}

// AppendFunc appends middleware functions to the chain.
// Given middlewares are added to the end of the chain.
func (c ServerMiddlewareChain) AppendFunc(ms ...ServerMiddlewareFunc) ServerMiddlewareChain {
	return slices.Concat(c, toServerMiddleware(ms))
}

// Prepend prepends middlewares to the chain.
// Given middlewares are added to the front of the chain.
func (c ServerMiddlewareChain) Prepend(ms ...ServerMiddleware) ServerMiddlewareChain {
	return slices.Concat(ms, c)
}

// PrependFunc prepends middleware functions to the chain.
// Given middlewares are added to the front of the chain.
func (c ServerMiddlewareChain) PrependFunc(ms ...ServerMiddlewareFunc) ServerMiddlewareChain {
	return slices.Concat(toServerMiddleware(ms), c)
}

// InsertAt inserts middlewares at the given index.
// For index<=0, middlewares are added at the beginning of the chain.
// For index>=len(c), middlewares are added at the end of the chain.
//
//	       ┌──────┬──────┬──────┬──────┬─────┬────────┐
//	chain  │ m[0] │ m[1] │ m[2] │ m[3] │ ... │ m[n-1] │
//	       ├──────┼──────┼──────┼──────┼─────┼────────┤
//	       ↑      ↑      ↑      ↑      ↑     ↑        ↑
//	index  0      1      2      3      4    n-1       n
func (c ServerMiddlewareChain) InsertAt(index int, ms ...ServerMiddleware) ServerMiddlewareChain {
	return insertAt(index, c, ms)
}

// InsertAtFunc inserts middleware functions at the given index.
func (c ServerMiddlewareChain) InsertAtFunc(index int, ms ...ServerMiddlewareFunc) ServerMiddlewareChain {
	return insertAt(index, c, toServerMiddleware(ms))
}

// InsertAll inserts the given middlewares before and after each middleware in the chain.
// Middlewares are inserted at indexes 0 through n.
// Calling InsertAll on an empty chain returns an empty chain.
//
//	insert ○      ○      ○      ○      ○      ○       ○
//	       ┌──────┬──────┬──────┬──────┬─────┬────────┐
//	chain  │ m[0] │ m[1] │ m[2] │ m[3] │ ... │ m[n-1] │
//	       ├──────┼──────┼──────┼──────┼─────┼────────┤
//	       ↑      ↑      ↑      ↑      ↑     ↑        ↑
//	index  0      1      2      3      4    n-1       n
func (c ServerMiddlewareChain) InsertAll(ms ...ServerMiddleware) ServerMiddlewareChain {
	return insertAll(c, ms)
}

// InsertAllFunc inserts the given middleware functions before and after each middleware in the chain.
func (c ServerMiddlewareChain) InsertAllFunc(ms ...ServerMiddlewareFunc) ServerMiddlewareChain {
	return insertAll(c, toServerMiddleware(ms))
}

// InsertBeforeAll inserts the given middlewares before each middleware in the chain.
// Middlewares are inserted at indexes 0 through n-1.
// Calling InsertBeforeAll on an empty chain returns an empty chain.
//
//	insert ○      ○      ○      ○      ○      ○       ×
//	       ┌──────┬──────┬──────┬──────┬─────┬────────┐
//	chain  │ m[0] │ m[1] │ m[2] │ m[3] │ ... │ m[n-1] │
//	       ├──────┼──────┼──────┼──────┼─────┼────────┤
//	       ↑      ↑      ↑      ↑      ↑     ↑        ↑
//	index  0      1      2      3      4    n-1       n
func (c ServerMiddlewareChain) InsertBeforeAll(ms ...ServerMiddleware) ServerMiddlewareChain {
	return insertBeforeAll(c, ms)
}

// InsertBeforeAllFunc inserts the given middleware functions before each middleware in the chain.
func (c ServerMiddlewareChain) InsertBeforeAllFunc(ms ...ServerMiddlewareFunc) ServerMiddlewareChain {
	return insertBeforeAll(c, toServerMiddleware(ms))
}

// InsertAfterAll inserts the given middlewares after each middleware in the chain.
// Middlewares are inserted at indexes 1 through n.
// Calling InsertAfterAll on an empty chain returns an empty chain.
//
//	insert ×      ○      ○      ○      ○      ○       ○
//	       ┌──────┬──────┬──────┬──────┬─────┬────────┐
//	chain  │ m[0] │ m[1] │ m[2] │ m[3] │ ... │ m[n-1] │
//	       ├──────┼──────┼──────┼──────┼─────┼────────┤
//	       ↑      ↑      ↑      ↑      ↑     ↑        ↑
//	index  0      1      2      3      4    n-1       n
func (c ServerMiddlewareChain) InsertAfterAll(ms ...ServerMiddleware) ServerMiddlewareChain {
	return insertAfterAll(c, ms)
}

// InsertAfterAllFunc inserts the given middleware functions after each middleware in the chain.
func (c ServerMiddlewareChain) InsertAfterAllFunc(ms ...ServerMiddlewareFunc) ServerMiddlewareChain {
	return insertAfterAll(c, toServerMiddleware(ms))
}

func toServerMiddleware(fs []ServerMiddlewareFunc) ServerMiddlewareChain {
	ms := make(ServerMiddlewareChain, 0, len(fs))
	for _, f := range fs {
		ms = append(ms, f)
	}
	return ms
}
