package middleware

import (
	"net/http"
	"slices"
)

var (
	_ ClientMiddleware = &ClientMiddlewareChain{}
	_ ClientMiddleware = ClientMiddlewareFunc(nil)
)

// NewRoundTripper returns rt wrapped with the client-side middlewares ms.
// The first middleware becomes the outermost.
func NewRoundTripper(rt http.RoundTripper, ms ...ClientMiddleware) http.RoundTripper {
	return ClientMiddlewareChain(ms).Terminate(rt)
}

// ClientMiddlewareChain is the client-side middleware chain.
// A ClientMiddlewareChain is itself a [ClientMiddleware], so chains can be nested.
type ClientMiddlewareChain []ClientMiddleware

// ClientMiddleware implements [ClientMiddleware].
func (c ClientMiddlewareChain) ClientMiddleware(next http.RoundTripper) http.RoundTripper {
	return c.Terminate(next)
}

// Terminate wraps rt with the middlewares in the chain and returns the result.
// The first middleware in the chain becomes the outermost.
func (c ClientMiddlewareChain) Terminate(rt http.RoundTripper) http.RoundTripper {
	for _, m := range slices.Backward(c) {
		rt = m.ClientMiddleware(rt)
	}
	return rt
}

// TerminateFunc is like [ClientMiddlewareChain.Terminate] but takes a function.
func (c ClientMiddlewareChain) TerminateFunc(rt RoundTripperFunc) http.RoundTripper {
	return c.Terminate(RoundTripperFunc(rt))
}

// Append appends middlewares to the chain.
// Given middlewares are added to the end of the chain.
func (c ClientMiddlewareChain) Append(ms ...ClientMiddleware) ClientMiddlewareChain {
	return slices.Concat(c, ms)
}

// AppendFunc appends middleware functions to the chain.
// Given middlewares are added to the end of the chain.
func (c ClientMiddlewareChain) AppendFunc(ms ...ClientMiddlewareFunc) ClientMiddlewareChain {
	return slices.Concat(c, toClientMiddleware(ms))
}

// Prepend prepends middlewares to the chain.
// Given middlewares are added to the front of the chain.
func (c ClientMiddlewareChain) Prepend(ms ...ClientMiddleware) ClientMiddlewareChain {
	return slices.Concat(ms, c)
}

// PrependFunc prepends middleware functions to the chain.
// Given middlewares are added to the front of the chain.
func (c ClientMiddlewareChain) PrependFunc(ms ...ClientMiddlewareFunc) ClientMiddlewareChain {
	return slices.Concat(toClientMiddleware(ms), c)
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
func (c ClientMiddlewareChain) InsertAt(index int, ms ...ClientMiddleware) ClientMiddlewareChain {
	return insertAt(index, c, ms)
}

// InsertAtFunc inserts middleware functions at the given index.
func (c ClientMiddlewareChain) InsertAtFunc(index int, ms ...ClientMiddlewareFunc) ClientMiddlewareChain {
	return insertAt(index, c, toClientMiddleware(ms))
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
func (c ClientMiddlewareChain) InsertAll(ms ...ClientMiddleware) ClientMiddlewareChain {
	return insertAll(c, ms)
}

// InsertAllFunc inserts the given middleware functions before and after each middleware in the chain.
func (c ClientMiddlewareChain) InsertAllFunc(ms ...ClientMiddlewareFunc) ClientMiddlewareChain {
	return insertAll(c, toClientMiddleware(ms))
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
func (c ClientMiddlewareChain) InsertBeforeAll(ms ...ClientMiddleware) ClientMiddlewareChain {
	return insertBeforeAll(c, ms)
}

// InsertBeforeAllFunc inserts the given middleware functions before each middleware in the chain.
func (c ClientMiddlewareChain) InsertBeforeAllFunc(ms ...ClientMiddlewareFunc) ClientMiddlewareChain {
	return insertBeforeAll(c, toClientMiddleware(ms))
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
func (c ClientMiddlewareChain) InsertAfterAll(ms ...ClientMiddleware) ClientMiddlewareChain {
	return insertAfterAll(c, ms)
}

// InsertAfterAllFunc inserts the given middleware functions after each middleware in the chain.
func (c ClientMiddlewareChain) InsertAfterAllFunc(ms ...ClientMiddlewareFunc) ClientMiddlewareChain {
	return insertAfterAll(c, toClientMiddleware(ms))
}

func toClientMiddleware(fs []ClientMiddlewareFunc) ClientMiddlewareChain {
	ms := make(ClientMiddlewareChain, 0, len(fs))
	for _, f := range fs {
		ms = append(ms, f)
	}
	return ms
}
