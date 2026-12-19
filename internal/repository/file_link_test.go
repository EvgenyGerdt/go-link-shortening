package repository

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestFileRepository_Create(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		url            string
		breakStorage   bool
		wantCreateErr  bool
		expectedGetErr error
		expectedURL    string
	}{
		{
			name:        "link persists after repository recreation",
			id:          "abc123",
			url:         "https://example.com",
			expectedURL: "https://example.com",
		},
		{
			name:           "rollback on save error",
			id:             "abc123",
			url:            "https://example.com",
			breakStorage:   true,
			wantCreateErr:  true,
			expectedGetErr: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "storage.json")

			repo, err := NewFileRepository(path)
			if err != nil {
				t.Fatalf("failed to create repository: %v", err)
			}

			if tt.breakStorage {
				repo.fileStorage = filepath.Join(
					dir,
					"nonexistent",
					"storage.json",
				)
			}

			err = repo.Create(tt.id, tt.url)

			if (err != nil) != tt.wantCreateErr {
				t.Fatalf(
					"Create() error = %v, wantErr = %v",
					err,
					tt.wantCreateErr,
				)
			}

			if !tt.wantCreateErr {
				repo, err = NewFileRepository(path)
				if err != nil {
					t.Fatalf("failed to recreate repository: %v", err)
				}
			}

			url, err := repo.GetByID(tt.id)

			if !errors.Is(err, tt.expectedGetErr) {
				t.Errorf(
					"GetByID() error = %v, expected %v",
					err,
					tt.expectedGetErr,
				)
			}

			if url != tt.expectedURL {
				t.Errorf(
					"GetByID() URL = %q, expected %q",
					url,
					tt.expectedURL,
				)
			}
		})
	}
}
