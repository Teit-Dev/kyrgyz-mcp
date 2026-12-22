package server

import (
	"bufio"
	"crypto/sha256"
	"crypto/subtle"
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

// HTTPConfig configures the HTTP mode.
type HTTPConfig struct {
	Token     string // if set, /mcp needs "Authorization: Bearer <token>"
	PerMinute int    // requests per minute from one address, or one IPv6 /64; 0 means no limit
}

// Handler serves MCP over Streamable HTTP at /mcp and a health check at /healthz.
func Handler(s *mcp.Server, c HTTPConfig) http.Handler {
	var h http.Handler = mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return s },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: 1 << 20})
	h = http.NewCrossOriginProtection().Handler(h)
	h = noBatch(atMost(4*runtime.GOMAXPROCS(0), h))
	limit := func(h http.Handler) http.Handler {
		if c.PerMinute <= 0 {
			return h
		}
		return (&limiter{perMinute: c.PerMinute, seen: map[string]*visitor{}}).wrap(h)
	}
	h = limit(h)
	if token := strings.TrimSpace(c.Token); token != "" {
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

// noBatch refuses JSON-RPC batches: they are gone from the protocol since
// 2025-06-18, and one batch would pass the rate limit as one request.
func noBatch(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			body := bufio.NewReader(r.Body)
			for {
				b, err := body.ReadByte()
				if err != nil {
					break
				}
				if strings.IndexByte(" \t\r\n", b) >= 0 {
					continue
				}
				if b == '[' {
					http.Error(w, "batches are not supported", http.StatusBadRequest)
					return
				}
				_ = body.UnreadByte()
				break
			}
			r.Body = struct {
				io.Reader
				io.Closer
			}{body, r.Body}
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

// The peer address is used as is: X-Forwarded-For can be forged by a client.
func (l *limiter) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		// One IPv6 client has a whole /64 of addresses.
		if a, err := netip.ParseAddr(ip); err == nil && a.Unmap().Is6() {
			if p, err := a.WithZone("").Prefix(64); err == nil {
				ip = p.String()
			}
		}
		if !l.allow(ip, time.Now()) {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
