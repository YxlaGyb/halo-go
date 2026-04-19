package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"

	"openolah/internal/cache"
)

type RBACService struct {
	db        *gorm.DB
	cache     cache.Cache
	cacheTTL  time.Duration
	cacheLock sync.RWMutex
	permCache map[string][]Permission
}

func NewRBACService(db *gorm.DB, cacheType string, cacheOpts ...cache.CacheOption) (*RBACService, error) {
	cacheInstance, err := cache.NewCache(cacheType, cacheOpts...)
	if err != nil {
		return nil, err
	}

	return &RBACService{
		db:        db,
		cache:     cacheInstance,
		cacheTTL:  5 * time.Minute,
		permCache: make(map[string][]Permission),
	}, nil
}

func (s *RBACService) getCacheKey(userID uint) string {
	return fmt.Sprintf("user_permissions:%d", userID)
}

func (s *RBACService) getPermissionsFromDB(userID uint) ([]Permission, error) {
	var bindings []RoleBinding
	err := s.db.Preload("Role").Where("user_id = ?", userID).Find(&bindings).Error
	if err != nil {
		return nil, err
	}

	var permissions []Permission
	for _, binding := range bindings {
		var perms []Permission
		if err := json.Unmarshal([]byte(binding.Role.Permissions), &perms); err != nil {
			continue
		}
		permissions = append(permissions, perms...)
	}

	return permissions, nil
}

func (s *RBACService) getPermissions(ctx context.Context, userID uint) ([]Permission, error) {
	cacheKey := s.getCacheKey(userID)

	s.cacheLock.RLock()
	if cached, ok := s.permCache[cacheKey]; ok {
		s.cacheLock.RUnlock()
		return cached, nil
	}
	s.cacheLock.RUnlock()

	if s.cache != nil {
		cached, err := s.cache.Get(ctx, cacheKey)
		if err == nil {
			if perms, ok := cached.([]Permission); ok {
				s.cacheLock.Lock()
				s.permCache[cacheKey] = perms
				s.cacheLock.Unlock()
				return perms, nil
			}
		}
	}

	permissions, err := s.getPermissionsFromDB(userID)
	if err != nil {
		return nil, err
	}

	s.cacheLock.Lock()
	s.permCache[cacheKey] = permissions
	s.cacheLock.Unlock()

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, permissions, cache.WithTTL(s.cacheTTL))
	}

	return permissions, nil
}

func (s *RBACService) CheckPermission(ctx context.Context, userID uint, permission *Permission) (bool, error) {
	permissions, err := s.getPermissions(ctx, userID)
	if err != nil {
		return false, err
	}

	if len(permissions) == 0 {
		return false, nil
	}

	return permission.Match(permissions), nil
}

func (s *RBACService) GetUserPermissions(ctx context.Context, userID uint) ([]Permission, error) {
	return s.getPermissions(ctx, userID)
}

func (s *RBACService) InvalidateCache(userID uint) {
	cacheKey := s.getCacheKey(userID)

	s.cacheLock.Lock()
	delete(s.permCache, cacheKey)
	s.cacheLock.Unlock()

	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), cacheKey)
	}
}

func (s *RBACService) CreateRole(role *Role) error {
	return s.db.Create(role).Error
}

func (s *RBACService) UpdateRole(role *Role) error {
	return s.db.Save(role).Error
}

func (s *RBACService) DeleteRole(id uint) error {
	return s.db.Delete(&Role{}, id).Error
}

func (s *RBACService) GetRole(id uint) (*Role, error) {
	var role Role
	err := s.db.First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (s *RBACService) GetAllRoles() ([]Role, error) {
	var roles []Role
	err := s.db.Find(&roles).Error
	return roles, err
}

func (s *RBACService) CreateRoleBinding(binding *RoleBinding) error {
	err := s.db.Create(binding).Error
	if err != nil {
		return err
	}
	s.InvalidateCache(binding.UserID)
	return nil
}

func (s *RBACService) DeleteRoleBinding(id uint) error {
	var binding RoleBinding
	if err := s.db.First(&binding, id).Error; err != nil {
		return err
	}
	userID := binding.UserID

	err := s.db.Delete(&binding, id).Error
	if err != nil {
		return err
	}
	s.InvalidateCache(userID)
	return nil
}

func (s *RBACService) GetUserRoleBindings(userID uint) ([]RoleBinding, error) {
	var bindings []RoleBinding
	err := s.db.Preload("Role").Where("user_id = ?", userID).Find(&bindings).Error
	return bindings, err
}

func (s *RBACService) HasPermission(ctx context.Context, userID uint, resource Resource, action string) (bool, error) {
	permission := NewPermission(resource, action)
	return s.CheckPermission(ctx, userID, permission)
}

func (s *RBACService) CanCreate(ctx context.Context, userID uint, resource Resource) (bool, error) {
	return s.HasPermission(ctx, userID, resource, ActionCreate)
}

func (s *RBACService) CanRead(ctx context.Context, userID uint, resource Resource) (bool, error) {
	return s.HasPermission(ctx, userID, resource, ActionRead)
}

func (s *RBACService) CanUpdate(ctx context.Context, userID uint, resource Resource) (bool, error) {
	return s.HasPermission(ctx, userID, resource, ActionUpdate)
}

func (s *RBACService) CanDelete(ctx context.Context, userID uint, resource Resource) (bool, error) {
	return s.HasPermission(ctx, userID, resource, ActionDelete)
}
