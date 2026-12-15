package middleware_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/aileron-projects/go-middleware"
	"github.com/aileron-projects/go-tester"
)

type testHandler struct {
	called bool
}

func (h *testHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.called = true
}

type testServerMiddleware struct {
	name string
	list *[]string
}

func (m *testServerMiddleware) ServerMiddleware(next http.Handler) http.Handler {
	return middleware.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*m.list = append(*m.list, m.name)
		next.ServeHTTP(w, r)
	})
}

func TestNewHandler(t *testing.T) {
	t.Parallel()
	t.Run("no middleware", func(t *testing.T) {
		h := &testHandler{}
		got := middleware.NewHandler(h)
		got.ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
	})
	t.Run("single middleware", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		got := middleware.NewHandler(h, m1)
		got.ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m1"}, list)
	})
	t.Run("double middleware", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		m2 := &testServerMiddleware{name: "m2", list: &list}
		got := middleware.NewHandler(h, m1, m2)
		got.ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m1", "m2"}, list)
	})
}

func TestServerMiddlewareChain_ServerMiddleware(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := &testServerMiddleware{name: "m2", list: &list}
	m3 := &testServerMiddleware{name: "m3", list: &list}
	m4 := &testServerMiddleware{name: "m4", list: &list}

	c1 := middleware.ServerMiddlewareChain{m1, m2}
	c2 := middleware.ServerMiddlewareChain{m3, m4}
	got := c1.Append(c2)
	got.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m1", "m2", "m3", "m4"}, list)
}

func TestServerMiddlewareChain_Terminate(t *testing.T) {
	t.Parallel()
	t.Run("no middleware", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		c1 := middleware.ServerMiddlewareChain{}
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{}, list)
	})
	t.Run("single middleware", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		c1 := middleware.ServerMiddlewareChain{m1}
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m1"}, list)
	})
	t.Run("multiple middleware", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		m2 := &testServerMiddleware{name: "m2", list: &list}
		c1 := middleware.ServerMiddlewareChain{m1, m2}
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m1", "m2"}, list)
	})
}

func TestServerMiddlewareChain_TerminateFunc(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := &testServerMiddleware{name: "m2", list: &list}
	c1 := middleware.ServerMiddlewareChain{m1, m2}
	c1.TerminateFunc(h.ServeHTTP).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m1", "m2"}, list)
}

func TestServerMiddlewareChain_Append(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := &testServerMiddleware{name: "m2", list: &list}
	m3 := &testServerMiddleware{name: "m3", list: &list}
	c1 := middleware.ServerMiddlewareChain{m1}
	got := c1.Append(m2, m3)
	got.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m1", "m2", "m3"}, list)
}

func TestServerMiddlewareChain_AppendFunc(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := (&testServerMiddleware{name: "m2", list: &list}).ServerMiddleware
	m3 := (&testServerMiddleware{name: "m3", list: &list}).ServerMiddleware
	c1 := middleware.ServerMiddlewareChain{m1}
	got := c1.AppendFunc(m2, m3)
	got.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m1", "m2", "m3"}, list)
}

func TestServerMiddlewareChain_Prepend(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := &testServerMiddleware{name: "m2", list: &list}
	m3 := &testServerMiddleware{name: "m3", list: &list}
	c1 := middleware.ServerMiddlewareChain{m1}
	got := c1.Prepend(m2, m3)
	got.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m2", "m3", "m1"}, list)
}

func TestServerMiddlewareChain_PrependFunc(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := (&testServerMiddleware{name: "m2", list: &list}).ServerMiddleware
	m3 := (&testServerMiddleware{name: "m3", list: &list}).ServerMiddleware
	c1 := middleware.ServerMiddlewareChain{m1}
	got := c1.PrependFunc(m2, m3)
	got.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m2", "m3", "m1"}, list)
}

func TestServerMiddlewareChain_InsertAt(t *testing.T) {
	t.Parallel()
	t.Run("-1", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		m2 := &testServerMiddleware{name: "m2", list: &list}
		m3 := &testServerMiddleware{name: "m3", list: &list}
		c1 := middleware.ServerMiddlewareChain{}
		c1 = c1.InsertAt(-1, m1)
		c1 = c1.InsertAt(-1, m2, m3)
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m2", "m3", "m1"}, list)
	})
	t.Run("0", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		m2 := &testServerMiddleware{name: "m2", list: &list}
		m3 := &testServerMiddleware{name: "m3", list: &list}
		c1 := middleware.ServerMiddlewareChain{}
		c1 = c1.InsertAt(0, m1)
		c1 = c1.InsertAt(0, m2, m3)
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m2", "m3", "m1"}, list)
	})
	t.Run("1", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		m2 := &testServerMiddleware{name: "m2", list: &list}
		m3 := &testServerMiddleware{name: "m3", list: &list}
		m4 := &testServerMiddleware{name: "m4", list: &list}
		c1 := middleware.ServerMiddlewareChain{}
		c1 = c1.InsertAt(1, m1)
		c1 = c1.InsertAt(1, m2, m3)
		c1 = c1.InsertAt(1, m4)
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m1", "m4", "m2", "m3"}, list)
	})
	t.Run("2", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := &testServerMiddleware{name: "m1", list: &list}
		m2 := &testServerMiddleware{name: "m2", list: &list}
		m3 := &testServerMiddleware{name: "m3", list: &list}
		m4 := &testServerMiddleware{name: "m4", list: &list}
		c1 := middleware.ServerMiddlewareChain{}
		c1 = c1.InsertAt(2, m1)
		c1 = c1.InsertAt(2, m2, m3)
		c1 = c1.InsertAt(2, m4)
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m1", "m2", "m4", "m3"}, list)
	})
	t.Run("func", func(t *testing.T) {
		list := []string{}
		h := &testHandler{}
		m1 := (&testServerMiddleware{name: "m1", list: &list}).ServerMiddleware
		m2 := (&testServerMiddleware{name: "m2", list: &list}).ServerMiddleware
		m3 := (&testServerMiddleware{name: "m3", list: &list}).ServerMiddleware
		m4 := (&testServerMiddleware{name: "m4", list: &list}).ServerMiddleware
		c1 := middleware.ServerMiddlewareChain{}
		c1 = c1.InsertAtFunc(2, m1)
		c1 = c1.InsertAtFunc(2, m2, m3)
		c1 = c1.InsertAtFunc(2, m4)
		c1.Terminate(h).ServeHTTP(nil, nil)
		tester.AssertEqual(t, true, h.called)
		tester.AssertDeepEqual(t, []string{"m1", "m2", "m4", "m3"}, list)
	})
}

func TestServerMiddlewareChain_InsertAll(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := &testServerMiddleware{name: "m2", list: &list}
	m3 := &testServerMiddleware{name: "m3", list: &list}
	m4 := &testServerMiddleware{name: "m4", list: &list}
	c1 := middleware.ServerMiddlewareChain{m1}
	c1 = c1.InsertAll(m2)
	c1 = c1.InsertAll(m3, m4)
	c1.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m3", "m4", "m2", "m3", "m4", "m1", "m3", "m4", "m2", "m3", "m4"}, list)
}

func TestServerMiddlewareChain_InsertAllFunc(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := (&testServerMiddleware{name: "m2", list: &list}).ServerMiddleware
	m3 := (&testServerMiddleware{name: "m3", list: &list}).ServerMiddleware
	m4 := (&testServerMiddleware{name: "m4", list: &list}).ServerMiddleware
	c1 := middleware.ServerMiddlewareChain{m1}
	c1 = c1.InsertAllFunc(m2)
	c1 = c1.InsertAllFunc(m3, m4)
	c1.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m3", "m4", "m2", "m3", "m4", "m1", "m3", "m4", "m2", "m3", "m4"}, list)
}

func TestServerMiddlewareChain_InsertBeforeAll(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := &testServerMiddleware{name: "m2", list: &list}
	m3 := &testServerMiddleware{name: "m3", list: &list}
	m4 := &testServerMiddleware{name: "m4", list: &list}
	c1 := middleware.ServerMiddlewareChain{m1}
	c1 = c1.InsertBeforeAll(m2)
	c1 = c1.InsertBeforeAll(m3, m4)
	c1.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m3", "m4", "m2", "m3", "m4", "m1"}, list)
}

func TestServerMiddlewareChain_InsertBeforeAllFunc(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := (&testServerMiddleware{name: "m2", list: &list}).ServerMiddleware
	m3 := (&testServerMiddleware{name: "m3", list: &list}).ServerMiddleware
	m4 := (&testServerMiddleware{name: "m4", list: &list}).ServerMiddleware
	c1 := middleware.ServerMiddlewareChain{m1}
	c1 = c1.InsertBeforeAllFunc(m2)
	c1 = c1.InsertBeforeAllFunc(m3, m4)
	c1.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m3", "m4", "m2", "m3", "m4", "m1"}, list)
}

func TestServerMiddlewareChain_InsertAfterAll(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := &testServerMiddleware{name: "m2", list: &list}
	m3 := &testServerMiddleware{name: "m3", list: &list}
	m4 := &testServerMiddleware{name: "m4", list: &list}
	c1 := middleware.ServerMiddlewareChain{m1}
	c1 = c1.InsertAfterAll(m2)
	c1 = c1.InsertAfterAll(m3, m4)
	c1.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m1", "m3", "m4", "m2", "m3", "m4"}, list)
}

func TestServerMiddlewareChain_InsertAfterAllFunc(t *testing.T) {
	t.Parallel()
	list := []string{}
	h := &testHandler{}
	m1 := &testServerMiddleware{name: "m1", list: &list}
	m2 := (&testServerMiddleware{name: "m2", list: &list}).ServerMiddleware
	m3 := (&testServerMiddleware{name: "m3", list: &list}).ServerMiddleware
	m4 := (&testServerMiddleware{name: "m4", list: &list}).ServerMiddleware
	c1 := middleware.ServerMiddlewareChain{m1}
	c1 = c1.InsertAfterAllFunc(m2)
	c1 = c1.InsertAfterAllFunc(m3, m4)
	c1.Terminate(h).ServeHTTP(nil, nil)
	tester.AssertEqual(t, true, h.called)
	tester.AssertDeepEqual(t, []string{"m1", "m3", "m4", "m2", "m3", "m4"}, list)
}

func TestServerMiddlewareChain_doesNotModifyExistingSlices(t *testing.T) {
	t.Parallel()
	list := []string{}
	newM := func(name string) middleware.ServerMiddleware {
		return &testServerMiddleware{name: name, list: &list}
	}
	a, b, c, d, x, y := newM("A"), newM("B"), newM("C"), newM("D"), newM("x"), newM("y")
	fx, fy, fd := x.ServerMiddleware, y.ServerMiddleware, d.ServerMiddleware

	// names returns the names of the middlewares in the order they are called.
	names := func(chain middleware.ServerMiddlewareChain) []string {
		list = list[:0]
		chain.Terminate(&testHandler{}).ServeHTTP(nil, nil)
		return slices.Clone(list)
	}
	// withSpareCap returns a chain of ms that has spare capacity,
	// as chains built by repeated Append usually do.
	withSpareCap := func(ms ...middleware.ServerMiddleware) middleware.ServerMiddlewareChain {
		return append(make(middleware.ServerMiddlewareChain, 0, len(ms)+10), ms...)
	}

	t.Run("Append", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		ms := withSpareCap(x, y)
		got := base.Append(ms...)
		// Calling it again on the same base or with the same arguments must not break got.
		_ = withSpareCap(d).Append(ms...)
		_ = base.Append(d)
		tester.AssertDeepEqual(t, []string{"A", "B", "C", "x", "y"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{x, y}, ms)
	})

	t.Run("AppendFunc", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		got := base.AppendFunc(fx, fy)
		// Calling it again on the same base must not break got.
		_ = base.AppendFunc(fd)
		tester.AssertDeepEqual(t, []string{"A", "B", "C", "x", "y"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
	})

	t.Run("Prepend", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		ms := withSpareCap(x, y)
		got := base.Prepend(ms...)
		// Calling it again on the same base or with the same arguments must not break got.
		_ = withSpareCap(d).Prepend(ms...)
		_ = base.Prepend(d)
		tester.AssertDeepEqual(t, []string{"x", "y", "A", "B", "C"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{x, y}, ms)
	})

	t.Run("PrependFunc", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		got := base.PrependFunc(fx, fy)
		// Calling it again on the same base must not break got.
		_ = base.PrependFunc(fd)
		tester.AssertDeepEqual(t, []string{"x", "y", "A", "B", "C"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
	})

	t.Run("InsertAt", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		ms := withSpareCap(x, y)
		got := base.InsertAt(1, ms...)
		// Calling it again on the same base or with the same arguments must not break got.
		_ = withSpareCap(d).InsertAt(1, ms...)
		_ = base.InsertAt(1, d)
		tester.AssertDeepEqual(t, []string{"A", "x", "y", "B", "C"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{x, y}, ms)
	})

	t.Run("InsertAtFunc", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		got := base.InsertAtFunc(1, fx, fy)
		// Calling it again on the same base must not break got.
		_ = base.InsertAtFunc(1, fd)
		tester.AssertDeepEqual(t, []string{"A", "x", "y", "B", "C"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
	})

	t.Run("InsertAll", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		ms := withSpareCap(x, y)
		got := base.InsertAll(ms...)
		// Calling it again on the same base or with the same arguments must not break got.
		_ = withSpareCap(d).InsertAll(ms...)
		_ = base.InsertAll(d)
		tester.AssertDeepEqual(t, []string{"x", "y", "A", "x", "y", "B", "x", "y", "C", "x", "y"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{x, y}, ms)
	})

	t.Run("InsertAllFunc", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		got := base.InsertAllFunc(fx, fy)
		// Calling it again on the same base must not break got.
		_ = base.InsertAllFunc(fd)
		tester.AssertDeepEqual(t, []string{"x", "y", "A", "x", "y", "B", "x", "y", "C", "x", "y"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
	})

	t.Run("InsertBeforeAll", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		ms := withSpareCap(x, y)
		got := base.InsertBeforeAll(ms...)
		// Calling it again on the same base or with the same arguments must not break got.
		_ = withSpareCap(d).InsertBeforeAll(ms...)
		_ = base.InsertBeforeAll(d)
		tester.AssertDeepEqual(t, []string{"x", "y", "A", "x", "y", "B", "x", "y", "C"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{x, y}, ms)
	})

	t.Run("InsertBeforeAllFunc", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		got := base.InsertBeforeAllFunc(fx, fy)
		// Calling it again on the same base must not break got.
		_ = base.InsertBeforeAllFunc(fd)
		tester.AssertDeepEqual(t, []string{"x", "y", "A", "x", "y", "B", "x", "y", "C"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
	})

	t.Run("InsertAfterAll", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		ms := withSpareCap(x, y)
		got := base.InsertAfterAll(ms...)
		// Calling it again on the same base or with the same arguments must not break got.
		_ = withSpareCap(d).InsertAfterAll(ms...)
		_ = base.InsertAfterAll(d)
		tester.AssertDeepEqual(t, []string{"A", "x", "y", "B", "x", "y", "C", "x", "y"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{x, y}, ms)
	})

	t.Run("InsertAfterAllFunc", func(t *testing.T) {
		base := withSpareCap(a, b, c)
		got := base.InsertAfterAllFunc(fx, fy)
		// Calling it again on the same base must not break got.
		_ = base.InsertAfterAllFunc(fd)
		tester.AssertDeepEqual(t, []string{"A", "x", "y", "B", "x", "y", "C", "x", "y"}, names(got))
		tester.AssertDeepEqual(t, middleware.ServerMiddlewareChain{a, b, c}, base)
	})
}
