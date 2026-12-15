package main

import (
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/aileron-projects/go-middleware"
)

func main() {
	chain := middleware.ClientMiddlewareChain{}  // Create an empty chain.
	chain = chain.AppendFunc(logging, userAgent) // Append middlewares.
	roundTripper := chain.TerminateFunc(hello)   // Terminate with the round tripper.

	req, _ := http.NewRequest(http.MethodGet, "http://localhost:8080/hello", nil)
	resp, err := roundTripper.RoundTrip(req)
	if err != nil {
		log.Println(err)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println(err)
		return
	}
	log.Println(string(body))
}

// logging prints request info.
func logging(next http.RoundTripper) http.RoundTripper {
	return middleware.RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
		log.Println(r.Proto, r.Method, r.URL)
		return next.RoundTrip(r)
	})
}

// userAgent sets the User-Agent header.
func userAgent(next http.RoundTripper) http.RoundTripper {
	return middleware.RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context()) // RoundTrippers should not modify the original request.
		r.Header.Set("User-Agent", "my-client")
		return next.RoundTrip(r)
	})
}

// hello returns a dummy response that echoes the User-Agent header.
func hello(r *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader("hello, " + r.UserAgent())),
		Request:    r,
	}, nil
}
