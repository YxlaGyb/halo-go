package installer

import (
	"context"
	"encoding/json"

	"golang.org/x/crypto/bcrypt"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/extension/settings"
	"openolah/internal/extension/core"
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
	client resource.ExtensionClient
}

func NewInstaller(client resource.ExtensionClient) *Installer {
	return &Installer{client: client}
}

func (i *Installer) InitializeSystem(req *SetupRequest) error {
	ctx := context.Background()

	if err := i.createDefaultRoles(ctx); err != nil {
		return err
	}

	if err := i.createDefaultAuthProviders(ctx); err != nil {
		return err
	}

	if err := i.createDefaultMenus(ctx); err != nil {
		return err
	}

	if err := i.createDefaultSettings(ctx, req); err != nil {
		return err
	}

	if err := i.createSuperAdmin(ctx, req); err != nil {
		return err
	}

	return nil
}

func (i *Installer) createSuperAdmin(ctx context.Context, req *SetupRequest) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userName := req.Username
	user := security.NewUser(userName)
	user.Spec = security.UserSpec{
		DisplayName: req.Username,
		Email:       req.Email,
		Password:    string(hashedPassword),
	}
	user.Metadata.Labels["username"] = req.Username
	user.Metadata.Labels["role"] = "super-role"

	if err := i.client.Create(ctx, user); err != nil {
		return err
	}

	roleBindingName := userName + "-admin-binding"
	binding := security.NewRoleBinding(roleBindingName)
	binding.Spec = security.RoleBindingSpec{
		RoleRef: security.RoleRef{
			Kind: "Role",
			Name: "admin",
		},
		Subjects: []security.Subject{
			{
				Kind:      "User",
				Name:      userName,
				Namespace: "",
			},
		},
	}

	return i.client.Create(ctx, binding)
}

func (i *Installer) createDefaultRoles(ctx context.Context) error {
	roles, err := loadRoleDefinitions()
	if err != nil {
		return err
	}

	for _, r := range roles {
		if err := i.createOrUpdateRole(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

func (i *Installer) createOrUpdateRole(ctx context.Context, r RoleDefinition) error {
	existingRole, err := i.getRole(ctx, r.Name)
	if err != nil {
		role := security.NewRole(r.Name)
		role.Spec = security.RoleSpec{
			DisplayName: r.DisplayName,
			Rules:       r.Rules,
		}
		if r.SystemReserved {
			role.Metadata.Labels[security.RoleLabelSystemReserved] = "true"
		}
		if len(r.UIPermissions) > 0 {
			uiPermsJSON, _ := json.Marshal(r.UIPermissions)
			role.Metadata.GetAnnotations()["rbac.authorization.halo.run/ui-permissions"] = string(uiPermsJSON)
		}
		role.Metadata.GetAnnotations()["rbac.authorization.halo.run/display-name"] = r.DisplayName
		return i.client.Create(ctx, role)
	}

	return i.updateExistingRole(ctx, existingRole, r)
}

func (i *Installer) updateExistingRole(ctx context.Context, existingRole *security.Role, r RoleDefinition) error {
	annotations := existingRole.Metadata.GetAnnotations()
	needsUpdate := false

	if _, ok := annotations["rbac.authorization.halo.run/ui-permissions"]; !ok && len(r.UIPermissions) > 0 {
		uiPermsJSON, _ := json.Marshal(r.UIPermissions)
		annotations["rbac.authorization.halo.run/ui-permissions"] = string(uiPermsJSON)
		needsUpdate = true
	}
	if _, ok := annotations["rbac.authorization.halo.run/display-name"]; !ok {
		annotations["rbac.authorization.halo.run/display-name"] = r.DisplayName
		needsUpdate = true
	}
	if r.SystemReserved {
		if existingRole.Metadata.Labels == nil {
			existingRole.Metadata.Labels = make(map[string]string)
		}
		if existingRole.Metadata.Labels[security.RoleLabelSystemReserved] != "true" {
			existingRole.Metadata.Labels[security.RoleLabelSystemReserved] = "true"
			needsUpdate = true
		}
	}

	if needsUpdate {
		return i.client.Update(ctx, existingRole)
	}
	return nil
}

func (i *Installer) getRole(ctx context.Context, name string) (*security.Role, error) {
	role := &security.Role{}
	err := i.client.Get(ctx, name, role)
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (i *Installer) createDefaultSettings(ctx context.Context, req *SetupRequest) error {
	defaultSettings := []struct {
		key   string
		value string
	}{
		{key: "site_title", value: req.SiteTitle},
		{key: "language", value: req.Language},
		{key: "external_url", value: req.ExternalUrl},
		{key: "blog_description", value: "Welcome to my blog"},
		{key: "posts_per_page", value: "10"},
	}

	for _, s := range defaultSettings {
		cmName := "setting-" + s.key
		_, err := i.getConfigMap(ctx, cmName)
		if err != nil {
			cm := settings.NewConfigMap(cmName)
			cm.Data = map[string]string{"value": s.value}
			if err := i.client.Create(ctx, cm); err != nil {
				return err
			}
		}
	}

	return nil
}

func (i *Installer) getConfigMap(ctx context.Context, name string) (*settings.ConfigMap, error) {
	cm := &settings.ConfigMap{}
	err := i.client.Get(ctx, name, cm)
	if err != nil {
		return nil, err
	}
	return cm, nil
}

func (i *Installer) createDefaultAuthProviders(ctx context.Context) error {
	localProvider := core.NewAuthProvider("local")
	localProvider.Spec = core.AuthProviderSpec{
		DisplayName: "Local",
		Enabled:     true,
	}
	localProvider.Metadata.Labels["auth.halo.run/auth-binding"] = "false"
	localProvider.Metadata.Labels["auth.halo.run/privileged"] = "true"

	existing := &core.AuthProvider{}
	err := i.client.Get(ctx, "local", existing)
	if err != nil {
		return i.client.Create(ctx, localProvider)
	}
	return nil
}

func (i *Installer) createDefaultMenus(ctx context.Context) error {
	mainMenu := core.NewMenu("main-menu")
	mainMenu.Spec = core.MenuSpec{
		DisplayName: "主菜单",
	}

	existing := &core.Menu{}
	err := i.client.Get(ctx, "main-menu", existing)
	if err != nil {
		return i.client.Create(ctx, mainMenu)
	}
	return nil
}
