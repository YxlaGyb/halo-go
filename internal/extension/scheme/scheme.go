package scheme

import (
	"reflect"

	"openolah/internal/extension/content"
	"openolah/internal/extension/core"
	"openolah/internal/extension/migration"
	"openolah/internal/extension/plugin"
	"openolah/internal/extension/resource"
	"openolah/internal/extension/security"
	"openolah/internal/extension/settings"
)

func NewDefaultSchemeManager() *resource.SchemeManager {
	mgr := resource.NewSchemeManager()

	registerContentSchemes(mgr)
	registerSecuritySchemes(mgr)
	registerSettingSchemes(mgr)
	registerCoreSchemes(mgr)
	registerPluginSchemes(mgr)
	registerMigrationSchemes(mgr)

	return mgr
}

func registerContentSchemes(mgr *resource.SchemeManager) {
	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: content.PostGroup, Version: content.PostVersion, Kind: content.PostKind},
		content.PostPlural,
		content.PostSingular,
		reflect.TypeOf(content.Post{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: content.CategoryGroup, Version: content.CategoryVersion, Kind: content.CategoryKind},
		content.CategoryPlural,
		content.CategorySingular,
		reflect.TypeOf(content.Category{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: content.TagGroup, Version: content.TagVersion, Kind: content.TagKind},
		content.TagPlural,
		content.TagSingular,
		reflect.TypeOf(content.Tag{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: content.SinglePageGroup, Version: content.SinglePageVersion, Kind: content.SinglePageKind},
		content.SinglePagePlural,
		content.SinglePageSingular,
		reflect.TypeOf(content.SinglePage{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: content.CommentGroup, Version: content.CommentVersion, Kind: content.CommentKind},
		content.CommentPlural,
		content.CommentSingular,
		reflect.TypeOf(content.Comment{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: content.SnapshotGroup, Version: content.SnapshotVersion, Kind: content.SnapshotKind},
		content.SnapshotPlural,
		content.SnapshotSingular,
		reflect.TypeOf(content.Snapshot{}),
	))
}

func registerSecuritySchemes(mgr *resource.SchemeManager) {
	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: security.UserGroup, Version: security.UserVersion, Kind: security.UserKind},
		security.UserPlural,
		security.UserSingular,
		reflect.TypeOf(security.User{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: security.RoleGroup, Version: security.RoleVersion, Kind: security.RoleKind},
		security.RolePlural,
		security.RoleSingular,
		reflect.TypeOf(security.Role{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: security.RoleBindingGroup, Version: security.RoleBindingVersion, Kind: security.RoleBindingKind},
		security.RoleBindingPlural,
		security.RoleBindingSingular,
		reflect.TypeOf(security.RoleBinding{}),
	))
}

func registerSettingSchemes(mgr *resource.SchemeManager) {
	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: settings.SettingGroup, Version: settings.SettingVersion, Kind: settings.SettingKind},
		settings.SettingPlural,
		settings.SettingSingular,
		reflect.TypeOf(settings.Setting{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: settings.ConfigMapGroup, Version: settings.ConfigMapVersion, Kind: settings.ConfigMapKind},
		settings.ConfigMapPlural,
		settings.ConfigMapSingular,
		reflect.TypeOf(settings.ConfigMap{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: settings.SecretGroup, Version: settings.SecretVersion, Kind: settings.SecretKind},
		settings.SecretPlural,
		settings.SecretSingular,
		reflect.TypeOf(settings.Secret{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: settings.AnnotationSettingGroup, Version: settings.AnnotationSettingVersion, Kind: settings.AnnotationSettingKind},
		settings.AnnotationSettingPlural,
		settings.AnnotationSettingSingular,
		reflect.TypeOf(settings.AnnotationSetting{}),
	))
}

func registerCoreSchemes(mgr *resource.SchemeManager) {
	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: core.MenuGroup, Version: core.MenuVersion, Kind: core.MenuKind},
		core.MenuPlural,
		core.MenuSingular,
		reflect.TypeOf(core.Menu{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: core.CounterGroup, Version: core.CounterVersion, Kind: core.CounterKind},
		core.CounterPlural,
		core.CounterSingular,
		reflect.TypeOf(core.Counter{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: core.AuthProviderGroup, Version: core.AuthProviderVersion, Kind: core.AuthProviderKind},
		core.AuthProviderPlural,
		core.AuthProviderSingular,
		reflect.TypeOf(core.AuthProvider{}),
	))

	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: core.MediaFileGroup, Version: core.MediaFileVersion, Kind: core.MediaFileKind},
		core.MediaFilePlural,
		core.MediaFileSingular,
		reflect.TypeOf(core.MediaFile{}),
	))
}

func registerPluginSchemes(mgr *resource.SchemeManager) {
	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: plugin.PluginGroup, Version: plugin.PluginVersion, Kind: plugin.PluginKind},
		"plugins",
		"plugin",
		reflect.TypeOf(plugin.Plugin{}),
	))
}

func registerMigrationSchemes(mgr *resource.SchemeManager) {
	mgr.Register(resource.NewScheme(
		resource.GroupVersionKind{Group: migration.BackupGroup, Version: migration.BackupVersion, Kind: migration.BackupKind},
		migration.BackupPlural,
		migration.BackupSingular,
		reflect.TypeOf(migration.Backup{}),
	))
}
