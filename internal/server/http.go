package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/time/rate"
)

// HTTPConfig configures the HTTP mode.
type HTTPConfig struct {
	Token     string // if set, /mcp needs "Authorization: Bearer <token>"
	PerMinute int    // requests per minute from one IP; 0 means no limit
}

// Handler serves MCP over Streamable HTTP at /mcp and a health check at /healthz.
func Handler(s *mcp.Server, c HTTPConfig) http.Handler {
	var h http.Handler = mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return s },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: 1 << 20})
	h = http.NewCrossOriginProtection().Handler(h)
	if c.Token != "" {
		h = requireToken(c.Token, h)
	}
	if c.PerMinute > 0 {
		h = (&limiter{perMinute: c.PerMinute, seen: map[string]*visitor{}}).wrap(h)
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", h)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}

func requireToken(token string, next http.Handler) http.Handler {
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		sum := sha256.Sum256([]byte(got))
		if !ok || subtle.ConstantTimeCompare(sum[:], want[:]) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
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
		if !l.allow(ip, time.Now()) {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
