package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wyw14/cry-138/internal/model"
)

func (s *Store) SaveSnapshot(snapshot model.Snapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	path := filepath.Join(s.dir, "snapshot.json")
	temporary := path + ".next"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return fmt.Errorf("write snapshot: %w", err)
	}
	file, err := os.OpenFile(temporary, os.O_RDWR, 0o644)
	if err != nil {
		return fmt.Errorf("open snapshot: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync snapshot: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close snapshot: %w", err)
	}
	if err := os.Rename(temporary, path); err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	return nil
}

func (s *Store) LoadSnapshot() (model.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.dir, "snapshot.json")
	data, err := os.ReadFile(path)
	if errorsIsNotExist(err) {
		return model.Snapshot{}, nil
	}
	if err != nil {
		return model.Snapshot{}, fmt.Errorf("read snapshot: %w", err)
	}
	var snapshot model.Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return model.Snapshot{}, fmt.Errorf("decode snapshot: %w", err)
	}
	return snapshot, nil
}

func errorsIsNotExist(err error) bool {
	return err != nil && os.IsNotExist(err)
}
