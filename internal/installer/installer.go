package installer

import (
"time"

"golang.org/x/crypto/bcrypt"
"gorm.io/gorm"

"openolah/internal/auth"
"openolah/internal/models"
)

type SetupRequest struct {
Username    string `json:"username" binding:"required"`
Password    string `json:"password" binding:"required,min=6"`
Email       string `json:"email" binding:"required,email"`
SiteTitle   string `json:"site_title" binding:"required"`
Language    string `json:"language"`
ExternalUrl string `json:"external_url"`
}

type InitializationChecker interface {
IsInitialized() bool
}

type Installer struct {
db *gorm.DB
}

func NewInstaller(db *gorm.DB) *Installer {
return &Installer{db: db}
}

func (i *Installer) InitializeSystem(req *SetupRequest) error {
	return i.db.Transaction(func(tx *gorm.DB) error {
		if err := i.createDefaultRoles(tx); err != nil {
			return err
		}

		if err := i.createDefaultSettings(tx, req); err != nil {
			return err
		}

		if err := i.createSuperAdmin(tx, req); err != nil {
			return err
		}

		return nil
	})
}

func (i *Installer) createSuperAdmin(tx *gorm.DB, req *SetupRequest) error {
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
if err != nil {
return err
}

user := models.User{
Username: req.Username,
Email:    req.Email,
Password: string(hashedPassword),
Nickname: req.Username,
}

if err := tx.Create(&user).Error; err != nil {
return err
}

var adminRole auth.Role
if err := tx.Where("name = ?", "admin").First(&adminRole).Error; err != nil {
return err
}

roleBinding := auth.RoleBinding{
RoleID:   adminRole.ID,
UserID:   user.ID,
UserType: "user",
}

if err := tx.Create(&roleBinding).Error; err != nil {
return err
}

return nil
}

func (i *Installer) createDefaultRoles(tx *gorm.DB) error {
roles := []auth.Role{
{
Name:        "admin",
Description: "Administrator role with full permissions",
Permissions: `["*"]`,
},
{
Name:        "author",
Description: "Author role can create and manage own content",
Permissions: `["post:create","post:edit","post:delete","tag:create","category:create"]`,
},
{
Name:        "guest",
Description: "Guest role with read-only access",
Permissions: `["post:read"]`,
},
}

for _, role := range roles {
var existingRole auth.Role
if err := tx.Where("name = ?", role.Name).First(&existingRole).Error; err == gorm.ErrRecordNotFound {
if err := tx.Create(&role).Error; err != nil {
return err
}
}
}

return nil
}

func (i *Installer) createDefaultSettings(tx *gorm.DB, req *SetupRequest) error {
defaultSettings := []models.Setting{
{Key: "site_title", Value: req.SiteTitle},
{Key: "language", Value: req.Language},
{Key: "external_url", Value: req.ExternalUrl},
{Key: "blog_description", Value: "Welcome to my blog"},
{Key: "posts_per_page", Value: "10"},
}

for _, setting := range defaultSettings {
var existingSetting models.Setting
if err := tx.Where("`key` = ?", setting.Key).First(&existingSetting).Error; err == gorm.ErrRecordNotFound {
setting.CreatedAt = time.Now()
setting.UpdatedAt = time.Now()
if err := tx.Create(&setting).Error; err != nil {
return err
}
}
}

return nil
}
