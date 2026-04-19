package setup

import (
	"os"
	"path/filepath"
	"sync"

	"gorm.io/gorm"
)

var (
	instance     *SetupState
	instanceOnce sync.Once
	dbInstance   *gorm.DB
)

type SetupState struct {
	initialized bool
	configPath  string
	mu          sync.RWMutex
}

func InitDB(db *gorm.DB) {
	dbInstance = db
}

func GetSetupState() *SetupState {
	instanceOnce.Do(func() {
		configPath := "./data/.setup"
		initialized := false
		if _, err := os.Stat(configPath); err == nil {
			initialized = true
		}
		instance = &SetupState{
			configPath:  configPath,
			initialized: initialized,
		}
	})
	return instance
}

func (s *SetupState) IsInitialized() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, err := os.Stat(s.configPath); err == nil {
		s.initialized = true
		return true
	}

	if dbInstance != nil {
		var count int64
		if err := dbInstance.Table("users").Where("role = ?", "super-admin").Count(&count).Error; err == nil && count > 0 {
			s.initialized = true
			return true
		}
	}

	s.initialized = false
	return false
}

func (s *SetupState) MarkInitialized() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.Create(s.configPath)
	if err != nil {
		return err
	}
	file.Close()

	s.initialized = true
	return nil
}

func IsInitialized() bool {
	return GetSetupState().IsInitialized()
}
