package incident

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/MoeForge/moego/json"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

// StartFromEnv is opt-in. The directory alone enables cleanup without capture.
func StartFromEnv(ctx context.Context) (*Recorder, error) {
	dir, key := os.Getenv("CLIPROXY_INCIDENT_DIR"), os.Getenv("CLIPROXY_INCIDENT_RECIPIENT")
	if dir == "" && key == "" {
		return nil, nil
	}
	if !filepath.IsAbs(dir) {
		return nil, errors.New("incident directory must be absolute")
	}
	r := &Recorder{dir: dir, history: make(map[string][]*entry)}
	if key != "" {
		recipient, err := age.ParseX25519Recipient(key)
		if err != nil {
			return nil, errors.New("invalid incident age public recipient")
		}
		r.recipient = recipient
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("incident directory must be private (0700) and not a symlink")
	}
	r.cleanup(time.Now())
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				r.cleanup(now)
			}
		}
	}()
	return r, nil
}

const prefix = "claude-incident-"

func (r *Recorder) save(v report) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var encrypted bytes.Buffer
	w, err := age.Encrypt(&encrypted, r.recipient)
	if err != nil {
		return err
	}
	if _, err = w.Write(data); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	stem := filepath.Join(r.dir, prefix+uuid.NewString())
	name := stem + ".tmp"
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(name)
	_, writeErr := f.Write(encrypted.Bytes())
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return errors.Join(writeErr, closeErr)
	}
	return os.Rename(name, stem+".age")
}

func (r *Recorder) cleanup(now time.Time) {
	cutoff := now.Add(-retention)
	r.mu.Lock()
	for key, window := range r.history {
		for len(window) > 0 && !window[0].At.After(cutoff) {
			window = window[1:]
		}
		if len(window) == 0 {
			delete(r.history, key)
		} else if len(window) != len(r.history[key]) {
			r.history[key] = slices.Clone(window)
		}
	}
	r.mu.Unlock()
	files, err := os.ReadDir(r.dir)
	if err != nil {
		log.Warn("Claude incident: cannot scan directory")
		return
	}
	for _, f := range files {
		name := f.Name()
		ext := filepath.Ext(name)
		if !strings.HasPrefix(name, prefix) || (ext != ".age" && ext != ".tmp") {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ext)
		if len(id) != 36 || uuid.Validate(id) != nil {
			continue
		}
		info, err := f.Info()
		if err != nil || !info.Mode().IsRegular() || info.ModTime().After(cutoff) {
			continue
		}
		if errRemove := os.Remove(filepath.Join(r.dir, name)); errRemove != nil && !os.IsNotExist(errRemove) {
			log.Warn("Claude incident: cannot delete expired report")
		}
	}
}
