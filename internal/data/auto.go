package data

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// auto downloads missing packages while the server is already running. Tools
// that need them work as soon as they are in place.
type auto struct {
	mu      sync.Mutex
	run     func() // nil if the automatic installation is off
	running bool
	last    time.Time // end of the last attempt
}

const retryAfter = 30 * time.Second

// AutoInstall starts to download the missing packages. After a failure the next
// call that needs the data tries again.
func (s *Store) AutoInstall(ctx context.Context, log *slog.Logger) {
	s.auto.mu.Lock()
	defer s.auto.mu.Unlock()
	s.auto.run = func() {
		for _, p := range Packages {
			if s.Installed(p) {
				continue
			}
			if err := s.Install(ctx, p, ""); err != nil {
				log.Warn("data package was not installed", "name", p.Name, "error", err)
				continue
			}
			log.Info("data package installed", "name", p.Name, "license", p.License)
		}
		s.auto.mu.Lock()
		defer s.auto.mu.Unlock()
		s.auto.running, s.auto.last = false, time.Now()
	}
	s.auto.start()
}

func (a *auto) start() {
	a.running = true
	go a.run()
}

// state tells what to do about a missing package, or "" if the automatic
// installation is off.
func (a *auto) state() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case a.run == nil:
		return ""
	case a.running:
		return "they are being downloaded, try again in a minute"
	case time.Since(a.last) > retryAfter:
		a.start()
		return "the first download failed, a new one has started, try again in a minute"
	}
	return "the download failed; check the internet connection and try again in a minute"
}

// repair removes a damaged package and downloads it again, if the automatic
// installation is on.
func (a *auto) repair(remove func() error) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.run == nil || a.running || remove() != nil {
		return false
	}
	a.start()
	return true
}
