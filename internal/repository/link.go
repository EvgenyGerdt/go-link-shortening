package repository

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"sync"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type linkRecord struct {
	UUID        string `json:"uuid"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type LinkRepository struct {
	mu          sync.RWMutex
	links       map[string]string
	records     []linkRecord
	fileStorage string
}

func NewLinkRepository(fileStorage string) (*LinkRepository, error) {
	r := &LinkRepository{
		links:       make(map[string]string),
		records:     make([]linkRecord, 0),
		fileStorage: fileStorage,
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
		r.links[record.ShortURL] = record.OriginalURL
	}

	return r, nil
}

func (r *LinkRepository) Create(id, url string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.links[id]; exists {
		return ErrAlreadyExists
	}

	uuid, err := generateUUID()
	if err != nil {
		return err
	}

	record := linkRecord{
		UUID:        uuid,
		ShortURL:    id,
		OriginalURL: url,
	}

	records := append(r.records, record)

	if err := r.save(records); err != nil {
		return err
	}

	r.records = records
	r.links[id] = url

	return nil
}

func (r *LinkRepository) GetByID(id string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	url, exists := r.links[id]
	if !exists {
		return "", ErrNotFound
	}

	return url, nil
}

func (r *LinkRepository) save(records []linkRecord) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.fileStorage, data, 0644)
}

func generateUUID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
