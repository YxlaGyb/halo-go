package security

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	RoleGroup    = ""
	RoleVersion  = "v1alpha1"
	RoleKind     = "Role"
	RolePlural   = "roles"
	RoleSingular = "role"
)

type Role struct {
	resource.BaseExtension `json:",inline"`
	Spec RoleSpec `json:"spec"`
}

func (r *Role) DeepCopy() resource.Extension {
	data, _ := json.Marshal(r)
	copy := &Role{}
	json.Unmarshal(data, copy)
	return copy
}

type RoleSpec struct {
	DisplayName string   `json:"displayName"`
	Namespaced  bool     `json:"namespaced"`
	Rules       []PolicyRule `json:"rules,omitempty"`
}

type PolicyRule struct {
	APIGroups    []string `json:"apiGroups,omitempty"`
	Resources    []string `json:"resources,omitempty"`
	ResourceNames []string `json:"resourceNames,omitempty"`
	NonResourceURLs []string `json:"nonResourceURLs,omitempty"`
	Verbs        []string `json:"verbs,omitempty"`
}

func NewRole(name string) *Role {
	return &Role{
		BaseExtension: resource.BaseExtension{
			APIVersion: RoleVersion,
			Kind:       RoleKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}

const (
	RoleLabelSystemReserved = "rbac.authorization.halo.run/system-reserved"
	RoleLabelHidden         = "halo.run/hidden"
	RoleLabelTemplate       = "halo.run/role-template"
)

func (r *Role) IsSystemReserved() bool {
	labels := r.Metadata.GetLabels()
	if val, ok := labels[RoleLabelSystemReserved]; ok {
		return val == "true"
	}
	return false
}
