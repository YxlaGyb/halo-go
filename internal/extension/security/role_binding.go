package security

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	RoleBindingGroup    = ""
	RoleBindingVersion  = "v1alpha1"
	RoleBindingKind     = "RoleBinding"
	RoleBindingPlural   = "rolebindings"
	RoleBindingSingular = "rolebinding"
)

type RoleBinding struct {
	resource.BaseExtension `json:",inline"`
	Spec RoleBindingSpec `json:"spec"`
}

func (r *RoleBinding) DeepCopy() resource.Extension {
	data, _ := json.Marshal(r)
	copy := &RoleBinding{}
	json.Unmarshal(data, copy)
	return copy
}

type RoleBindingSpec struct {
	RoleRef RoleRef `json:"roleRef"`
	Subjects []Subject `json:"subjects,omitempty"`
}

type RoleRef struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

type Subject struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
}

func NewRoleBinding(name string) *RoleBinding {
	return &RoleBinding{
		BaseExtension: resource.BaseExtension{
			APIVersion: RoleBindingVersion,
			Kind:       RoleBindingKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}
