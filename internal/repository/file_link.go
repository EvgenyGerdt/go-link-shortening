package repository

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type linkRecord struct {
	UUID        string `json:"uuid"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type FileRepository struct {
	*LinkRepository

	mu          sync.Mutex
	records     []linkRecord
	fileStorage string
}

func NewFileRepository(fileStorage string) (*FileRepository, error) {
	r := &FileRepository{
		LinkRepository: NewLinkRepository(),
		records:        make([]linkRecord, 0),
		fileStorage:    fileStorage,
	}

	data, err := os.ReadFile(fileStorage)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		if err := os.WriteFile(fileStorage, []byte("[]\n"), 0644); err != nil {
			return nil, err
		}

		return r, nil
	}

	if err := json.Unmarshal(data, &r.records); err != nil {
		return nil, err
	}

	for _, record := range r.records {
		if err := r.LinkRepository.Create(record.ShortURL, record.OriginalURL); err != nil {
			return nil, err
		}
	}

	return r, nil
}

func (r *FileRepository) Create(id, url string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	uuid, err := generateUUID()
	if err != nil {
		return err
	}

	if err := r.LinkRepository.Create(id, url); err != nil {
		return err
	}

	record := linkRecord{
		UUID:        uuid,
		ShortURL:    id,
		OriginalURL: url,
	}

	records := append(r.records, record)

	if err := r.save(records); err != nil {
		r.LinkRepository.delete(id)
		return err
	}

	r.records = records

	return nil
}

func (r *FileRepository) save(records []linkRecord) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(r.fileStorage)

	tmpFile, err := os.CreateTemp(dir, "*.tmp")
	if err != nil {
		return err
	}

	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return err
	}

	if err := tmpFile.Sync(); err != nil {
		tmpFile.Close()
		return err
	}

	if err := tmpFile.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpFile.Name(), r.fileStorage); err != nil {
		return err
	}

	return nil
}

func generateUUID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
