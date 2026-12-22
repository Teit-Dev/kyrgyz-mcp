package server

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/time/rate"
)

const maxBody = 1 << 20

// HTTPConfig configures the HTTP mode.
type HTTPConfig struct {
	Token     string // if set, /mcp needs "Authorization: Bearer <token>"
	PerMinute int    // requests per minute from one address, or one IPv6 /64; 0 means no limit
}

// Handler serves MCP over Streamable HTTP at /mcp and a health check at /healthz.
func Handler(s *mcp.Server, c HTTPConfig) http.Handler {
	token := strings.TrimSpace(c.Token)
	var h http.Handler = mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return s },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: maxBody,
			// The SDK refuses a foreign Host on a loopback address, because a web page
			// could reach the server that way. A page does not know the token, and a
			// proxy on the same machine sends the public name.
			DisableLocalhostProtection: token != ""})
	h = http.NewCrossOriginProtection().Handler(h)
	slots := 4 * runtime.GOMAXPROCS(0)
	h = atMost(slots, h)
	if c.PerMinute > 0 { // behind a proxy, with no limit, all clients share an address
		h = (&crowd{most: max(1, slots/4), open: map[string]*turn{}}).wrap(h)
	}
	h = readBody(h)
	limit := func(h http.Handler) http.Handler {
		if c.PerMinute <= 0 {
			return h
		}
		return (&limiter{perMinute: c.PerMinute, seen: map[string]*visitor{}}).wrap(h)
	}
	h = limit(h)
	if token != "" {
		// Requests without the token have their own limit. Behind one proxy
		// everybody has the same address, and strangers must not lock users out.
		h = requireToken(token, h, limit(http.HandlerFunc(unauthorized)))
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", h)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}

// atMost refuses requests above n at a time, so that a few clients cannot take
// all the memory.
func atMost(n int, next http.Handler) http.Handler {
	free := make(chan struct{}, n)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wait := time.NewTimer(5 * time.Second)
		defer wait.Stop()
		select {
		case free <- struct{}{}:
			defer func() { <-free }()
			next.ServeHTTP(w, r)
		case <-r.Context().Done():
		case <-wait.C:
			w.Header().Set("Retry-After", "5")
			http.Error(w, "the server is busy", http.StatusServiceUnavailable)
		}
	})
}

// crowd lets one address use only a part of the slots.
type crowd struct {
	most int
	mu   sync.Mutex
	open map[string]*turn
}

type turn struct {
	free  chan struct{}
	users int
}

func (c *crowd) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := address(r)
		c.mu.Lock()
		t := c.open[key]
		if t == nil {
			t = &turn{free: make(chan struct{}, c.most)}
			c.open[key] = t
		}
		t.users++
		c.mu.Unlock()
		defer func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			if t.users--; t.users == 0 {
				delete(c.open, key)
			}
		}()
		select {
		case t.free <- struct{}{}:
			defer func() { <-t.free }()
			next.ServeHTTP(w, r)
		case <-r.Context().Done():
		}
	})
}

// readBody takes the whole request before it gets a slot, so that slow clients
// hold none. It refuses JSON-RPC batches: they are gone from the protocol since
// 2025-06-18, and one batch would pass the rate limit as one request.
func readBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
			if err != nil {
				code := http.StatusBadRequest
				if tooLarge := (*http.MaxBytesError)(nil); errors.As(err, &tooLarge) {
					code = http.StatusRequestEntityTooLarge
				}
				http.Error(w, "the request could not be read: "+err.Error(), code)
				return
			}
			if bytes.HasPrefix(bytes.TrimLeft(body, " \t\r\n"), []byte("[")) {
				http.Error(w, "batches are not supported", http.StatusBadRequest)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		next.ServeHTTP(w, r)
	})
}

func unauthorized(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

func requireToken(token string, next, refuse http.Handler) http.Handler {
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, got, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		sum := sha256.Sum256([]byte(got))
		if !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(sum[:], want[:]) != 1 {
			refuse.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type visitor struct {
	bucket *rate.Limiter
	last   time.Time
}

type limiter struct {
	perMinute int
	mu        sync.Mutex
	seen      map[string]*visitor
	swept     time.Time
}

func (l *limiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.swept) > time.Minute {
		for k, v := range l.seen {
			if now.Sub(v.last) > 2*time.Minute { // the bucket is full again
				delete(l.seen, k)
			}
		}
		l.swept = now
	}
	v := l.seen[ip]
	if v == nil {
		v = &visitor{bucket: rate.NewLimiter(rate.Limit(float64(l.perMinute)/60), l.perMinute)}
		l.seen[ip] = v
	}
	v.last = now
	return v.bucket.AllowN(now, 1)
}

// address identifies a client. One IPv6 client has a whole /64 of addresses.
func address(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if a, err := netip.ParseAddr(ip); err == nil && a.Unmap().Is6() {
		if p, err := a.WithZone("").Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip
}

// The peer address is used as is: X-Forwarded-For can be forged by a client.
func (l *limiter) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(address(r), time.Now()) {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
