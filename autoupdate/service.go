package autoupdate

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// Action identifies the exact button the user clicked. A stale or repeated
// click can never authorize a different step.
type Action int

const (
	Check Action = iota
	Download
	Install
	Done
)

func (a Action) Label() string {
	return [...]string{"Check for updates", "Download update", "Install update", "Update complete"}[a]
}

type Status struct {
	Action  Action
	Message string
	Busy    bool
}

// Service schedules metadata checks only. Download and Install each require
// their own explicit action, even when a release was discovered manually.
type Service struct {
	cfg              Config
	mu               sync.Mutex
	schedule, active context.CancelFunc
	status           Status
	release          release
	pkg              *staged
	notified         string
	store            func() bool
	apply            func(context.Context, Config, release, string, string) error
}

func (c Config) NewService() *Service {
	return &Service{cfg: c, store: Managed, apply: install, status: Status{Message: "Current version " + c.Version}}
}

func (c Config) Start() *Service { s := c.NewService(); s.SetEnabled(true); return s }

func (s *Service) Status() Status { s.mu.Lock(); defer s.mu.Unlock(); return s.status }

func (s *Service) SetEnabled(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, _ := version(s.cfg.Version); v == "" || (s.schedule != nil) == on {
		return
	}
	if !on {
		s.schedule()
		s.schedule = nil
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.schedule = cancel
	go func() {
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				_, err := s.Check(ctx)
				s.report(err)
				timer.Reset(6 * time.Hour)
			}
		}
	}()
}

// Cancel discards uninstalled downloads, including when a vault locks.
func (s *Service) Cancel() {
	s.mu.Lock()
	if s.active != nil {
		s.active()
	}
	var pkg *staged
	if !s.status.Busy && s.pkg != nil {
		pkg = s.pkg
		s.pkg = nil
		s.status = Status{Download, "Download " + s.release.Tag + " to continue.", false}
	}
	s.mu.Unlock()
	pkg.discard()
}
func (s *Service) Stop() { s.SetEnabled(false); s.Cancel() }

// Check never transfers a package. Background timers leave a pending
// download or installation alone.
func (s *Service) Check(ctx context.Context) (string, error) {
	if run := s.begin(ctx, Check); run != nil {
		return run()
	}
	return s.Status().Message, nil
}

// Begin starts an explicit settings action without blocking the UI.
func (s *Service) Begin(a Action) {
	if run := s.begin(context.Background(), a); run != nil {
		go func() {
			_, err := run()
			s.report(err)
		}()
	}
}

// report logs the cause of a failure when no caller receives the error. The
// UI only shows the general message in Status.
func (s *Service) report(err error) {
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.Warn("app update failed", "app", s.cfg.Name, "error", err)
	}
}

func (s *Service) begin(parent context.Context, a Action) func() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Busy || s.status.Action != a || a == Done || parent.Err() != nil {
		return nil
	}
	if v, _ := version(s.cfg.Version); v == "" || !validName.MatchString(s.cfg.Name) || !validName.MatchString(s.cfg.Repo) {
		s.status.Message = "Updates are available in release builds."
		return nil
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Minute)
	s.active = cancel
	s.status.Busy = true
	s.status.Message = [...]string{"Checking for updates…", "Downloading " + s.release.Tag + "…", "Installing " + s.release.Tag + "…"}[a]
	r, pkg := s.release, s.pkg
	return func() (string, error) {
		defer cancel()
		var err error
		var notify bool
		next := Status{Message: "You’re up to date."}
		switch a {
		case Check:
			managed := s.store()
			r, err = s.cfg.latest(ctx, selection{}, managed)
			if err != nil {
				next.Message = "Couldn’t check for updates. Try again."
			} else if r.Tag != "" {
				if managed {
					next.Message = r.Tag + " is available. Check your store for updates."
				} else {
					next.Action = Download
					next.Message = r.Tag + " is available."
				}
				notify = true
			}
		case Download:
			if s.store() {
				next.Message = r.Tag + " is available through your store."
				break
			}
			pkg, err = s.cfg.prepare(ctx, r)
			next.Action = Download
			next.Message = "Download failed. Try again."
			if err == nil {
				next = Status{Install, r.Tag + " downloaded and verified. Ready to install.", false}
			}
		case Install:
			if s.store() {
				next.Message = "Check your store for updates."
				break
			}
			next = Status{Download, "Package verification failed. Download again.", false}
			if err = pkg.verify(); err != nil {
				break
			}
			if err = ctx.Err(); err != nil {
				break
			}
			if s.store() || pkg.target != executable() {
				err = errors.New("installation changed")
				next = Status{Message: "Installation changed. Check again."}
				break
			}
			if err = s.apply(ctx, s.cfg, r, pkg.target, pkg.path); err != nil {
				next.Message = "Installation failed. Download again to retry."
				break
			}
			next = Status{Done, pkg.success(), false}
		}
		s.mu.Lock()
		if ctx.Err() != nil && next.Action != Done {
			err = ctx.Err()
			next = Status{Message: "Update canceled."}
			notify = false
		}
		if notify {
			notify = s.notified != r.Tag
			s.notified = r.Tag
		}
		s.active = nil
		s.release = r
		s.status = next
		s.pkg = nil
		if next.Action == Install {
			s.pkg = pkg
			pkg = nil
		}
		s.mu.Unlock()
		pkg.discard()
		if notify && s.cfg.Notify != nil {
			message := next.Message
			if next.Action == Download {
				message += " Open Settings to download the update."
			}
			s.cfg.Notify(message)
		}
		return next.Message, err
	}
}
