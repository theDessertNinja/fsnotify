package fsnotify

import (
	"os"
	"time"
)

type polling struct {
	*shared
	Events     chan Event
	Errors     chan error
	interval   time.Duration
	watchPaths map[string]os.FileInfo
}

func newPollingBackend(ev chan Event, errs chan error) (backend, error) {

	w := &polling{
		shared: newShared(ev, errs),
		Events: ev,
		Errors: errs,
	}

	go w.startWatching()
	return w, nil
}

func (w *polling) Add(name string) error {
	return w.AddWith(name)
}

func (w *polling) AddWith(path string, opts ...addOpt) error {
	return nil
}

func (w *polling) Remove(name string) error {
	return nil
}

func (w *polling) WatchList() []string {
	return nil
}

func (w *polling) Close() error {
	return nil
}

func (w *polling) xSupports(op Op) bool {
	return false
}

func (w *polling) startWatching() {
	// Setup here
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop() // Here to maintain compatibility with go versions < 1.23
	// loop forever here

	for range ticker.C {
		for _, path := range w.watchPaths {
			err := w.pollPath(path)
			if err != nil {
				return
			}
		}
	}
}

func (w *polling) pollPath(path os.FileInfo) error {
	return nil
}
