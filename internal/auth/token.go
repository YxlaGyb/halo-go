package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type APIToken struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Token       string         `gorm:"size:128;uniqueIndex" json:"token"`
	Name        string         `gorm:"size:100" json:"name"`
	UserID      uint           `gorm:"index" json:"user_id"`
	Permissions string         `gorm:"type:json" json:"permissions"`
	LastUsedAt  *time.Time     `json:"last_used_at"`
	ExpiresAt   *time.Time     `json:"expires_at"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (APIToken) TableName() string {
	return "api_tokens"
}

type TokenService struct {
	db *gorm.DB
}

func NewTokenService(db *gorm.DB) *TokenService {
	return &TokenService{db: db}
}

func (s *TokenService) GenerateToken(userID uint, name string, permissions string) (*APIToken, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}
	tokenString := hex.EncodeToString(tokenBytes)

	hashedToken, err := bcrypt.GenerateFromPassword([]byte(tokenString), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	apiToken := &APIToken{
		Token:       string(hashedToken),
		Name:        name,
		UserID:      userID,
		Permissions: permissions,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.db.Create(apiToken).Error; err != nil {
		return nil, err
	}

	apiToken.Token = tokenString
	return apiToken, nil
}

func (s *TokenService) ValidateToken(ctx context.Context, tokenString string) (*APIToken, error) {
	var tokens []APIToken
	if err := s.db.Where("is_active = ?", true).Find(&tokens).Error; err != nil {
		return nil, err
	}

	for _, token := range tokens {
		if err := bcrypt.CompareHashAndPassword([]byte(token.Token), []byte(tokenString)); err == nil {
			if token.ExpiresAt != nil && token.ExpiresAt.Before(time.Now()) {
				return nil, errors.New("token expired")
			}

			s.db.Model(token).Update("last_used_at", time.Now())
			return &token, nil
		}
	}

	return nil, errors.New("invalid token")
}

func (s *TokenService) GetToken(id uint) (*APIToken, error) {
	var token APIToken
	err := s.db.First(&token, id).Error
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (s *TokenService) GetUserTokens(userID uint) ([]APIToken, error) {
	var tokens []APIToken
	err := s.db.Where("user_id = ?", userID).Find(&tokens).Error
	return tokens, err
}

func (s *TokenService) DeactivateToken(id uint) error {
	return s.db.Model(&APIToken{}).Where("id = ?", id).Update("is_active", false).Error
}

func (s *TokenService) ActivateToken(id uint) error {
	return s.db.Model(&APIToken{}).Where("id = ?", id).Update("is_active", true).Error
}

func (s *TokenService) DeleteToken(id uint) error {
	return s.db.Delete(&APIToken{}, id).Error
}

func (s *TokenService) SetExpiration(id uint, expiresAt time.Time) error {
	return s.db.Model(&APIToken{}).Where("id = ?", id).Update("expires_at", expiresAt).Error
}
