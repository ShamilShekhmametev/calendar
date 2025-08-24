package storage

import (
	"fmt"
	"os"
)

type JsonStorage struct {
	*Storage
}

func NewJsonStorage(filename string) *JsonStorage {
	if filename == "" {
		fmt.Println("Пустое поле")
	}
	return &JsonStorage{
		&Storage{filename: filename},
	}
}

func (s *JsonStorage) Save(data []byte) error {
	err := os.WriteFile(s.GetFilename(), data, 0644)
	if err != nil {
		return err
	}
	return nil
}

func (s *JsonStorage) Load() ([]byte, error) {
	data, err := os.ReadFile(s.GetFilename())
	if err != nil {
		return nil, err
	}
	return data, nil
}
