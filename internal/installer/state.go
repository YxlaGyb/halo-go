package installer

import (
"time"

"gorm.io/gorm"

"openolah/internal/models"
)

const SystemInitializedKey = "system_initialized"

type StateManager struct {
db *gorm.DB
}

func NewStateManager(db *gorm.DB) *StateManager {
return &StateManager{db: db}
}

func (s *StateManager) IsInitialized() bool {
var setting models.Setting
err := s.db.Where("`key` = ?", SystemInitializedKey).First(&setting).Error
if err != nil {
return false
}
return setting.Value == "true"
}

func (s *StateManager) SetInitialized() error {
setting := models.Setting{
Key:       SystemInitializedKey,
Value:     "true",
CreatedAt: time.Now(),
UpdatedAt: time.Now(),
}

var existingSetting models.Setting
if err := s.db.Where("`key` = ?", SystemInitializedKey).First(&existingSetting).Error; err == gorm.ErrRecordNotFound {
return s.db.Create(&setting).Error
} else {
return s.db.Model(&existingSetting).Update("value", "true").Error
}
}
