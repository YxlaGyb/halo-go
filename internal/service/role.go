package service

import (
	"context"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
)

type RoleService interface {
	CreateRole(ctx context.Context, role *security.Role) error
	GetRole(ctx context.Context, name string) (*security.Role, error)
	ListRoles(ctx context.Context, opts resource.ListOptions) ([]security.Role, error)
	UpdateRole(ctx context.Context, role *security.Role) error
	DeleteRole(ctx context.Context, name string) error
}

type RoleBindingService interface {
	CreateRoleBinding(ctx context.Context, binding *security.RoleBinding) error
	GetRoleBinding(ctx context.Context, name string) (*security.RoleBinding, error)
	ListRoleBindings(ctx context.Context, opts resource.ListOptions) ([]security.RoleBinding, error)
	UpdateRoleBinding(ctx context.Context, binding *security.RoleBinding) error
	DeleteRoleBinding(ctx context.Context, name string) error
}

type roleService struct {
	client resource.ExtensionClient
}

type roleBindingService struct {
	client resource.ExtensionClient
}

func NewRoleService(client resource.ExtensionClient) RoleService {
	return &roleService{client: client}
}

func NewRoleBindingService(client resource.ExtensionClient) RoleBindingService {
	return &roleBindingService{client: client}
}

func (s *roleService) CreateRole(ctx context.Context, role *security.Role) error {
	return s.client.Create(ctx, role)
}

func (s *roleService) GetRole(ctx context.Context, name string) (*security.Role, error) {
	role := security.NewRole("")
	if err := s.client.Get(ctx, name, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *roleService) ListRoles(ctx context.Context, opts resource.ListOptions) ([]security.Role, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.RoleGroup,
		Version: security.RoleVersion,
		Kind:    security.RoleKind,
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	roles := make([]security.Role, 0, len(exts))
	for _, ext := range exts {
		if role, ok := ext.(*security.Role); ok {
			roles = append(roles, *role)
		}
	}
	return roles, nil
}

func (s *roleService) UpdateRole(ctx context.Context, role *security.Role) error {
	return s.client.Update(ctx, role)
}

func (s *roleService) DeleteRole(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   security.RoleGroup,
		Version: security.RoleVersion,
		Kind:    security.RoleKind,
	}
	return s.client.Delete(ctx, name, gvk)
}

func (s *roleBindingService) CreateRoleBinding(ctx context.Context, binding *security.RoleBinding) error {
	return s.client.Create(ctx, binding)
}

func (s *roleBindingService) GetRoleBinding(ctx context.Context, name string) (*security.RoleBinding, error) {
	binding := &security.RoleBinding{}
	if err := s.client.Get(ctx, name, binding); err != nil {
		return nil, err
	}
	return binding, nil
}

func (s *roleBindingService) ListRoleBindings(ctx context.Context, opts resource.ListOptions) ([]security.RoleBinding, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.RoleBindingGroup,
		Version: security.RoleBindingVersion,
		Kind:    security.RoleBindingKind,
	}
	exts, err := s.client.List(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	bindings := make([]security.RoleBinding, 0, len(exts))
	for _, ext := range exts {
		if binding, ok := ext.(*security.RoleBinding); ok {
			bindings = append(bindings, *binding)
		}
	}
	return bindings, nil
}

func (s *roleBindingService) UpdateRoleBinding(ctx context.Context, binding *security.RoleBinding) error {
	return s.client.Update(ctx, binding)
}

func (s *roleBindingService) DeleteRoleBinding(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   security.RoleBindingGroup,
		Version: security.RoleBindingVersion,
		Kind:    security.RoleBindingKind,
	}
	return s.client.Delete(ctx, name, gvk)
}
