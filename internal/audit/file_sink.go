package audit

import (
	"fmt"
	"os"
	"sync"
)

// fileSink appends JSON lines and supports reopen after SIGHUP / logrotate rename.
type fileSink struct {
	path string
	mu   sync.Mutex
	f    *os.File
}

func openFileSink(path string) (*fileSink, error) {
	s := &fileSink{path: path}
	if err := s.openLocked(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *fileSink) openLocked() error {
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	s.f = f
	return nil
}

func (s *fileSink) WriteLine(line []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.f == nil {
		return fmt.Errorf("audit file sink closed")
	}
	if _, err := s.f.Write(line); err != nil {
		return err
	}
	if _, err := s.f.Write([]byte{'\n'}); err != nil {
		return err
	}
	return nil
}

// Reopen closes and reopens the path (safe with logrotate create/rename + SIGHUP).
func (s *fileSink) Reopen() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.f != nil {
		_ = s.f.Close()
		s.f = nil
	}
	return s.openLocked()
}

func (s *fileSink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.f == nil {
		return nil
	}
	err := s.f.Close()
	s.f = nil
	return err
}
