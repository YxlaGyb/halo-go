package handlers

import (
	"context"
	"encoding/json"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/extension/settings"
)

var extClient resource.ExtensionClient

func SetExtensionClient(client resource.ExtensionClient) {
	extClient = client
}

func parseIntQuery(c *gin.Context, key string, defaultValue int) int {
	if val := c.Query(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil && i > 0 {
			return i
		}
	}
	return defaultValue
}

func createExtension(ctx context.Context, ext resource.Extension) error {
	return extClient.Create(ctx, ext)
}

func getExtension(ctx context.Context, name string, dest resource.Extension) error {
	return extClient.Get(ctx, name, dest)
}

func listExtensions(ctx context.Context, gvk resource.GroupVersionKind, opts resource.ListOptions) ([]resource.Extension, error) {
	return extClient.List(ctx, gvk, opts)
}

func updateExtension(ctx context.Context, ext resource.Extension) error {
	return extClient.Update(ctx, ext)
}

func deleteExtension(ctx context.Context, name string, gvk resource.GroupVersionKind) error {
	return extClient.Delete(ctx, name, gvk)
}

func createCategory(ctx context.Context, name string, spec content.CategorySpec) (*content.Category, error) {
	cat := content.NewCategory(name)
	cat.Spec = spec
	if err := createExtension(ctx, cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func getCategory(ctx context.Context, name string) (*content.Category, error) {
	cat := content.NewCategory("")
	if err := getExtension(ctx, name, cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func listCategories(ctx context.Context, opts resource.ListOptions) ([]content.Category, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.CategoryGroup,
		Version: content.CategoryVersion,
		Kind:    content.CategoryKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	categories := make([]content.Category, 0, len(exts))
	for _, ext := range exts {
		if cat, ok := ext.(*content.Category); ok {
			categories = append(categories, *cat)
		}
	}
	return categories, nil
}

func createTag(ctx context.Context, name string, spec content.TagSpec) (*content.Tag, error) {
	tag := content.NewTag(name)
	tag.Spec = spec
	if err := createExtension(ctx, tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func getTag(ctx context.Context, name string) (*content.Tag, error) {
	tag := content.NewTag("")
	if err := getExtension(ctx, name, tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func listTags(ctx context.Context, opts resource.ListOptions) ([]content.Tag, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.TagGroup,
		Version: content.TagVersion,
		Kind:    content.TagKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	tags := make([]content.Tag, 0, len(exts))
	for _, ext := range exts {
		if tag, ok := ext.(*content.Tag); ok {
			tags = append(tags, *tag)
		}
	}
	return tags, nil
}

func createUser(ctx context.Context, name string, spec security.UserSpec) (*security.User, error) {
	user := security.NewUser(name)
	user.Spec = spec
	if err := createExtension(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func getUser(ctx context.Context, name string) (*security.User, error) {
	user := &security.User{}
	if err := getExtension(ctx, name, user); err != nil {
		return nil, err
	}
	return user, nil
}

func listUsers(ctx context.Context, opts resource.ListOptions) ([]security.User, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.UserGroup,
		Version: security.UserVersion,
		Kind:    security.UserKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	users := make([]security.User, 0, len(exts))
	for _, ext := range exts {
		if user, ok := ext.(*security.User); ok {
			users = append(users, *user)
		}
	}
	return users, nil
}

func createRole(ctx context.Context, name string, spec security.RoleSpec) (*security.Role, error) {
	role := security.NewRole(name)
	role.Spec = spec
	if err := createExtension(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func getRole(ctx context.Context, name string) (*security.Role, error) {
	role := security.NewRole("")
	if err := getExtension(ctx, name, role); err != nil {
		return nil, err
	}
	return role, nil
}

func listRoles(ctx context.Context, opts resource.ListOptions) ([]security.Role, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.RoleGroup,
		Version: security.RoleVersion,
		Kind:    security.RoleKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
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

func createMenu(ctx context.Context, name string, spec core.MenuSpec) (*core.Menu, error) {
	menu := core.NewMenu(name)
	menu.Spec = spec
	if err := createExtension(ctx, menu); err != nil {
		return nil, err
	}
	return menu, nil
}

func getMenu(ctx context.Context, name string) (*core.Menu, error) {
	menu := &core.Menu{}
	if err := getExtension(ctx, name, menu); err != nil {
		return nil, err
	}
	return menu, nil
}

func listMenus(ctx context.Context, opts resource.ListOptions) ([]core.Menu, error) {
	gvk := resource.GroupVersionKind{
		Group:   core.MenuGroup,
		Version: core.MenuVersion,
		Kind:    core.MenuKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	menus := make([]core.Menu, 0, len(exts))
	for _, ext := range exts {
		if menu, ok := ext.(*core.Menu); ok {
			menus = append(menus, *menu)
		}
	}
	return menus, nil
}

func createSetting(ctx context.Context, name string, spec settings.SettingSpec) (*settings.Setting, error) {
	setting := settings.NewSetting(name)
	setting.Spec = spec
	if err := createExtension(ctx, setting); err != nil {
		return nil, err
	}
	return setting, nil
}

func getSetting(ctx context.Context, name string) (*settings.Setting, error) {
	setting := &settings.Setting{}
	if err := getExtension(ctx, name, setting); err != nil {
		return nil, err
	}
	return setting, nil
}

func createConfigMap(ctx context.Context, name string, data map[string]string) (*settings.ConfigMap, error) {
	cm := settings.NewConfigMap(name)
	cm.Data = data
	if err := createExtension(ctx, cm); err != nil {
		return nil, err
	}
	return cm, nil
}

func getConfigMap(ctx context.Context, name string) (*settings.ConfigMap, error) {
	cm := settings.NewConfigMap(name)
	if err := getExtension(ctx, cm.GetMetadata().GetName(), cm); err != nil {
		return nil, err
	}
	return cm, nil
}

func listConfigMaps(ctx context.Context, opts resource.ListOptions) ([]settings.ConfigMap, error) {
	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	configMaps := make([]settings.ConfigMap, 0, len(exts))
	for _, ext := range exts {
		if cm, ok := ext.(*settings.ConfigMap); ok {
			configMaps = append(configMaps, *cm)
		}
	}
	return configMaps, nil
}

func createSecret(ctx context.Context, name string, data map[string]string, secretType string) (*settings.Secret, error) {
	secret := settings.NewSecret(name)
	secret.Data = data
	secret.Type = secretType
	if err := createExtension(ctx, secret); err != nil {
		return nil, err
	}
	return secret, nil
}

func getSecret(ctx context.Context, name string) (*settings.Secret, error) {
	secret := &settings.Secret{}
	if err := getExtension(ctx, name, secret); err != nil {
		return nil, err
	}
	return secret, nil
}

func listSecrets(ctx context.Context, opts resource.ListOptions) ([]settings.Secret, error) {
	gvk := resource.GroupVersionKind{
		Group:   settings.SecretGroup,
		Version: settings.SecretVersion,
		Kind:    settings.SecretKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	secrets := make([]settings.Secret, 0, len(exts))
	for _, ext := range exts {
		if secret, ok := ext.(*settings.Secret); ok {
			secrets = append(secrets, *secret)
		}
	}
	return secrets, nil
}

func createCounter(ctx context.Context, name string, spec core.CounterSpec) (*core.Counter, error) {
	counter := core.NewCounter(name)
	counter.Spec = spec
	if err := createExtension(ctx, counter); err != nil {
		return nil, err
	}
	return counter, nil
}

func getCounter(ctx context.Context, name string) (*core.Counter, error) {
	counter := &core.Counter{}
	if err := getExtension(ctx, name, counter); err != nil {
		return nil, err
	}
	return counter, nil
}

func listCounters(ctx context.Context, opts resource.ListOptions) ([]core.Counter, error) {
	gvk := resource.GroupVersionKind{
		Group:   core.CounterGroup,
		Version: core.CounterVersion,
		Kind:    core.CounterKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	counters := make([]core.Counter, 0, len(exts))
	for _, ext := range exts {
		if counter, ok := ext.(*core.Counter); ok {
			counters = append(counters, *counter)
		}
	}
	return counters, nil
}

func createAuthProvider(ctx context.Context, name string, spec core.AuthProviderSpec) (*core.AuthProvider, error) {
	provider := core.NewAuthProvider(name)
	provider.Spec = spec
	if err := createExtension(ctx, provider); err != nil {
		return nil, err
	}
	return provider, nil
}

func getAuthProvider(ctx context.Context, name string) (*core.AuthProvider, error) {
	provider := core.NewAuthProvider("")
	if err := getExtension(ctx, name, provider); err != nil {
		return nil, err
	}
	return provider, nil
}

func listAuthProviders(ctx context.Context, opts resource.ListOptions) ([]core.AuthProvider, error) {
	gvk := resource.GroupVersionKind{
		Group:   core.AuthProviderGroup,
		Version: core.AuthProviderVersion,
		Kind:    core.AuthProviderKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	providers := make([]core.AuthProvider, 0, len(exts))
	for _, ext := range exts {
		if provider, ok := ext.(*core.AuthProvider); ok {
			providers = append(providers, *provider)
		}
	}
	return providers, nil
}

func createRoleBinding(ctx context.Context, name string, spec security.RoleBindingSpec) (*security.RoleBinding, error) {
	binding := security.NewRoleBinding(name)
	binding.Spec = spec
	if err := createExtension(ctx, binding); err != nil {
		return nil, err
	}
	return binding, nil
}

func getRoleBinding(ctx context.Context, name string) (*security.RoleBinding, error) {
	binding := &security.RoleBinding{}
	if err := getExtension(ctx, name, binding); err != nil {
		return nil, err
	}
	return binding, nil
}

func listRoleBindings(ctx context.Context, opts resource.ListOptions) ([]security.RoleBinding, error) {
	gvk := resource.GroupVersionKind{
		Group:   security.RoleBindingGroup,
		Version: security.RoleBindingVersion,
		Kind:    security.RoleBindingKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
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

func createAnnotationSetting(ctx context.Context, name string, spec settings.AnnotationSettingSpec) (*settings.AnnotationSetting, error) {
	setting := settings.NewAnnotationSetting(name)
	setting.Spec = spec
	if err := createExtension(ctx, setting); err != nil {
		return nil, err
	}
	return setting, nil
}

func getAnnotationSetting(ctx context.Context, name string) (*settings.AnnotationSetting, error) {
	setting := &settings.AnnotationSetting{}
	if err := getExtension(ctx, name, setting); err != nil {
		return nil, err
	}
	return setting, nil
}

func listAnnotationSettings(ctx context.Context, opts resource.ListOptions) ([]settings.AnnotationSetting, error) {
	gvk := resource.GroupVersionKind{
		Group:   settings.AnnotationSettingGroup,
		Version: settings.AnnotationSettingVersion,
		Kind:    settings.AnnotationSettingKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	settingsList := make([]settings.AnnotationSetting, 0, len(exts))
	for _, ext := range exts {
		if setting, ok := ext.(*settings.AnnotationSetting); ok {
			settingsList = append(settingsList, *setting)
		}
	}
	return settingsList, nil
}

func createComment(ctx context.Context, name string, spec content.CommentSpec) (*content.Comment, error) {
	comment := content.NewComment(name)
	comment.Spec = spec
	if err := createExtension(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

func getComment(ctx context.Context, name string) (*content.Comment, error) {
	comment := content.NewComment("")
	if err := getExtension(ctx, name, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

func listComments(ctx context.Context, opts resource.ListOptions) ([]content.Comment, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.CommentGroup,
		Version: content.CommentVersion,
		Kind:    content.CommentKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	comments := make([]content.Comment, 0, len(exts))
	for _, ext := range exts {
		if comment, ok := ext.(*content.Comment); ok {
			comments = append(comments, *comment)
		}
	}
	return comments, nil
}

func createMediaFile(ctx context.Context, name string, spec core.MediaFileSpec) (*core.MediaFile, error) {
	mf := core.NewMediaFile(name)
	mf.Spec = spec
	if err := createExtension(ctx, mf); err != nil {
		return nil, err
	}
	return mf, nil
}

func getMediaFile(ctx context.Context, name string) (*core.MediaFile, error) {
	mf := core.NewMediaFile("")
	if err := getExtension(ctx, name, mf); err != nil {
		return nil, err
	}
	return mf, nil
}

func listMediaFiles(ctx context.Context, opts resource.ListOptions) ([]core.MediaFile, error) {
	gvk := resource.GroupVersionKind{
		Group:   core.MediaFileGroup,
		Version: core.MediaFileVersion,
		Kind:    core.MediaFileKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	files := make([]core.MediaFile, 0, len(exts))
	for _, ext := range exts {
		if mf, ok := ext.(*core.MediaFile); ok {
			files = append(files, *mf)
		}
	}
	return files, nil
}

func createSnapshot(ctx context.Context, name string, spec content.SnapshotSpec) (*content.Snapshot, error) {
	snap := content.NewSnapshot(name)
	snap.Spec = spec
	if err := createExtension(ctx, snap); err != nil {
		return nil, err
	}
	return snap, nil
}

func getSnapshot(ctx context.Context, name string) (*content.Snapshot, error) {
	snap := content.NewSnapshot("")
	if err := getExtension(ctx, name, snap); err != nil {
		return nil, err
	}
	return snap, nil
}

func listSnapshots(ctx context.Context, opts resource.ListOptions) ([]content.Snapshot, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SnapshotGroup,
		Version: content.SnapshotVersion,
		Kind:    content.SnapshotKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	snaps := make([]content.Snapshot, 0, len(exts))
	for _, ext := range exts {
		if snap, ok := ext.(*content.Snapshot); ok {
			snaps = append(snaps, *snap)
		}
	}
	return snaps, nil
}

func createSinglePage(ctx context.Context, name string, spec content.SinglePageSpec) (*content.SinglePage, error) {
	page := content.NewSinglePage(name)
	page.Spec = spec
	if err := createExtension(ctx, page); err != nil {
		return nil, err
	}
	return page, nil
}

func getSinglePage(ctx context.Context, name string) (*content.SinglePage, error) {
	page := content.NewSinglePage("")
	if err := getExtension(ctx, name, page); err != nil {
		return nil, err
	}
	if page.Metadata.Labels == nil {
		page.Metadata.Labels = make(map[string]string)
	}
	if page.Metadata.Annotations == nil {
		page.Metadata.Annotations = make(map[string]string)
	}
	return page, nil
}

func listSinglePages(ctx context.Context, opts resource.ListOptions) ([]content.SinglePage, error) {
	gvk := resource.GroupVersionKind{
		Group:   content.SinglePageGroup,
		Version: content.SinglePageVersion,
		Kind:    content.SinglePageKind,
	}
	exts, err := listExtensions(ctx, gvk, opts)
	if err != nil {
		return nil, err
	}
	pages := make([]content.SinglePage, 0, len(exts))
	for _, ext := range exts {
		if page, ok := ext.(*content.SinglePage); ok {
			pages = append(pages, *page)
		}
	}
	return pages, nil
}

func createSettingRecord(ctx context.Context, name string, value string) error {
	cm := settings.NewConfigMap(name)
	cm.Data = map[string]string{"value": value}
	return createExtension(ctx, cm)
}

func getSettingRecord(ctx context.Context, name string) (string, error) {
	cm, err := getConfigMap(ctx, name)
	if err != nil {
		return "", err
	}
	if cm.Data == nil {
		return "", nil
	}
	return cm.Data["value"], nil
}

func updateSettingRecord(ctx context.Context, name string, value string) error {
	cm, err := getConfigMap(ctx, name)
	if err != nil {
		return createSettingRecord(ctx, name, value)
	}
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	cm.Data["value"] = value
	return updateExtension(ctx, cm)
}

func deleteSettingRecord(ctx context.Context, name string) error {
	gvk := resource.GroupVersionKind{
		Group:   settings.ConfigMapGroup,
		Version: settings.ConfigMapVersion,
		Kind:    settings.ConfigMapKind,
	}
	return deleteExtension(ctx, name, gvk)
}

func EnsureDefaultRoles(client resource.ExtensionClient) {
	ctx := context.Background()

	defaultRoles := []struct {
		name          string
		displayName   string
		rules         []security.PolicyRule
		uiPermissions []string
	}{
		{
			name:        "super-role",
			displayName: "Super Administrator",
			rules: []security.PolicyRule{
				{
					APIGroups: []string{"*"},
					Resources: []string{"*"},
					Verbs:     []string{"*"},
				},
			},
			uiPermissions: []string{"*"},
		},
		{
			name:        "admin",
			displayName: "Administrator",
			rules: []security.PolicyRule{
				{
					APIGroups: []string{"*"},
					Resources: []string{"*"},
					Verbs:     []string{"*"},
				},
			},
			uiPermissions: []string{"*"},
		},
		{
			name:        "author",
			displayName: "Author",
			rules: []security.PolicyRule{
				{
					APIGroups: []string{"content.halo.run"},
					Resources: []string{"posts", "tags", "categories"},
					Verbs:     []string{"create", "update", "delete", "get", "list"},
				},
			},
			uiPermissions: []string{"system:posts:view", "system:posts:manage", "system:tags:view", "system:tags:manage", "system:categories:view", "system:categories:manage"},
		},
		{
			name:        "guest",
			displayName: "Guest",
			rules: []security.PolicyRule{
				{
					APIGroups: []string{"content.halo.run"},
					Resources: []string{"posts"},
					Verbs:     []string{"get", "list"},
				},
			},
			uiPermissions: []string{"system:posts:view"},
		},
	}

	for _, r := range defaultRoles {
		existingRole := &security.Role{}
		err := client.Get(ctx, r.name, existingRole)
		if err != nil {
			role := security.NewRole(r.name)
			role.Spec = security.RoleSpec{
				DisplayName: r.displayName,
				Rules:       r.rules,
			}
			if len(r.uiPermissions) > 0 {
				uiPermsJSON, _ := json.Marshal(r.uiPermissions)
				role.Metadata.GetAnnotations()["rbac.authorization.halo.run/ui-permissions"] = string(uiPermsJSON)
				role.Metadata.GetAnnotations()["rbac.authorization.halo.run/display-name"] = r.displayName
			}
			if err := client.Create(ctx, role); err != nil {
				log.Printf("[EnsureDefaultRoles] Failed to create role %s: %v", r.name, err)
			} else {
				log.Printf("[EnsureDefaultRoles] Created role %s", r.name)
			}
		} else {
			annotations := existingRole.Metadata.GetAnnotations()
			needsUpdate := false
			if _, ok := annotations["rbac.authorization.halo.run/ui-permissions"]; !ok && len(r.uiPermissions) > 0 {
				uiPermsJSON, _ := json.Marshal(r.uiPermissions)
				annotations["rbac.authorization.halo.run/ui-permissions"] = string(uiPermsJSON)
				needsUpdate = true
			}
			if _, ok := annotations["rbac.authorization.halo.run/display-name"]; !ok {
				annotations["rbac.authorization.halo.run/display-name"] = r.displayName
				needsUpdate = true
			}
			if needsUpdate {
				if err := client.Update(ctx, existingRole); err != nil {
					log.Printf("[EnsureDefaultRoles] Failed to update role %s: %v", r.name, err)
				} else {
					log.Printf("[EnsureDefaultRoles] Updated role %s with ui-permissions", r.name)
				}
			}
		}
	}
}
