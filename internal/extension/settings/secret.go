package settings

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	SecretGroup    = ""
	SecretVersion  = "v1alpha1"
	SecretKind     = "Secret"
	SecretPlural   = "secrets"
	SecretSingular = "secret"
)

type Secret struct {
	resource.BaseExtension `json:",inline"`
	Data map[string]string `json:"data,omitempty"`
	Type string            `json:"type,omitempty"`
}

func (s *Secret) DeepCopy() resource.Extension {
	data, _ := json.Marshal(s)
	copy := &Secret{}
	json.Unmarshal(data, copy)
	return copy
}

func NewSecret(name string) *Secret {
	return &Secret{
		BaseExtension: resource.BaseExtension{
			APIVersion: SecretVersion,
			Kind:       SecretKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
		Data: make(map[string]string),
	}
}

const (
	SecretTypeOpaque = "Opaque"
)
