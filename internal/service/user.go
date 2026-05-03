package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
)

type UserService interface {
	CreateUser(ctx context.Context, username, email, password, nickname, role string) (*security.User, error)
	GetUser(ctx context.Context, name string) (*security.User, error)
	GetUserByUsername(ctx context.Context, username string) (*security.User, error)
	ListUsers(ctx context.Context, opts resource.ListOptions) ([]security.User, int64, error)
	UpdateUser(ctx context.Context, user *security.User) error
	DeleteUser(ctx context.Context, name string) error
	UpdatePassword(ctx context.Context, name string, oldPassword, newPassword string) error
	GetRole(ctx context.Context, name string) (*security.Role, error)
}

type userService struct {
	client resource.ExtensionClient
}

func NewUserService(client resource.ExtensionClient) UserService {
	return &userService{client: client}
}

func (s *userService) CreateUser(ctx context.Context, username, email, password, nickname, role string) (*security.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	if role == "" {
		role = "author"
	}

	if nickname == "" {
		nickname = username
	}

	name := uuid.New().String()
	spec := security.UserSpec{
		DisplayName: nickname,
		Email:       email,
		Password:    string(hashedPassword),
	}

	user := security.NewUser(name)
	user.Spec = spec
	user.Metadata.Labels["role"] = role
	user.Metadata.Labels["username"] = username

	if err := s.client.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) GetUser(ctx context.Context, name string) (*security.User, error) {
	user := security.NewUser(name)
	if err := s.client.Get(ctx, name, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) GetUserByUsername(ctx context.Context, username string) (*security.User, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}
	opts := resource.ListOptions{
		Labels: map[string]string{"username": username},
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	for _, ext := range exts {
		if user, ok := ext.(*security.User); ok {
			return user, nil
		}
	}
	return nil, nil
}

func (s *userService) ListUsers(ctx context.Context, opts resource.ListOptions) ([]security.User, int64, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, 0, err
	}
	users := make([]security.User, 0, len(exts))
	for _, ext := range exts {
		if user, ok := ext.(*security.User); ok {
			users = append(users, *user)
		}
	}
	return users, int64(len(users)), nil
}

func (s *userService) UpdateUser(ctx context.Context, user *security.User) error {
	return s.client.Update(ctx, user)
}

func (s *userService) DeleteUser(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}
	return s.client.Delete(ctx, name, gvk)
}

func (s *userService) UpdatePassword(ctx context.Context, name string, oldPassword, newPassword string) error {
	user, err := s.GetUser(ctx, name)
	if err != nil {
		return err
	}

	if oldPassword != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(user.Spec.Password), []byte(oldPassword)); err != nil {
			return err
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Spec.Password = string(hashedPassword)
	return s.UpdateUser(ctx, user)
}

func (s *userService) GetRole(ctx context.Context, name string) (*security.Role, error) {
	role := security.NewRole("")
	if err := s.client.Get(ctx, name, role); err != nil {
		return nil, err
	}
	return role, nil
}

func ConvertUserToHaloFormat(user security.User) map[string]interface{} {
	username := user.Metadata.Labels["username"]
	if username == "" {
		username = user.Metadata.Name
	}

	role := user.Metadata.Labels["role"]
	if role == "" {
		role = "author"
	}

	apiVersion := security.UserVersion
	if security.UserGroup != "" {
		apiVersion = security.UserGroup + "/" + security.UserVersion
	}

	return map[string]interface{}{
		"apiVersion": apiVersion,
		"kind":       security.UserKind,
		"metadata": map[string]interface{}{
			"name":              username,
			"creationTimestamp": user.Metadata.CreationTimestamp,
			"labels":            user.Metadata.Labels,
			"annotations":       user.Metadata.Annotations,
		},
		"spec": map[string]interface{}{
			"displayName": user.Spec.DisplayName,
			"email":       user.Spec.Email,
			"avatar":      user.Spec.Avatar,
			"bio":         user.Spec.Bio,
		},
	}
}

func BuildUserRoleObject(role *security.Role, roleName string) map[string]interface{} {
	if role == nil {
		return map[string]interface{}{
			"apiVersion": "v1alpha1",
			"kind":       "Role",
			"metadata": map[string]interface{}{
				"name": roleName,
			},
		}
	}

	annotations := role.Metadata.GetAnnotations()
	if _, ok := annotations["rbac.authorization.halo.run/display-name"]; !ok {
		if role.Spec.DisplayName != "" {
			annotations["rbac.authorization.halo.run/display-name"] = role.Spec.DisplayName
		}
	}

	return map[string]interface{}{
		"apiVersion": "v1alpha1",
		"kind":       "Role",
		"metadata": map[string]interface{}{
			"name":        role.Metadata.Name,
			"labels":      role.Metadata.GetLabels(),
			"annotations": annotations,
		},
	}
}

func BuildListedUser(user security.User, role *security.Role) map[string]interface{} {
	roleName := user.Metadata.Labels["role"]
	if roleName == "" {
		roleName = "author"
	}
	return map[string]interface{}{
		"user":  ConvertUserToHaloFormat(user),
		"roles": []interface{}{BuildUserRoleObject(role, roleName)},
	}
}

func GetUIPermissionsFromRole(role *security.Role) []string {
	if role == nil {
		return []string{}
	}
	annotations := role.Metadata.GetAnnotations()
	if uiPermsStr, ok := annotations["rbac.authorization.halo.run/ui-permissions"]; ok {
		var perms []string
		if err := json.Unmarshal([]byte(uiPermsStr), &perms); err == nil {
			return perms
		}
	}
	return []string{}
}
