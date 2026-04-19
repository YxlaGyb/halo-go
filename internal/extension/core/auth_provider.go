package core

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	AuthProviderGroup    = ""
	AuthProviderVersion  = "v1alpha1"
	AuthProviderKind     = "AuthProvider"
	AuthProviderPlural   = "authproviders"
	AuthProviderSingular = "authprovider"
)

type AuthProvider struct {
	resource.BaseExtension `json:",inline"`
	Spec AuthProviderSpec `json:"spec"`
}

func (a *AuthProvider) DeepCopy() resource.Extension {
	data, _ := json.Marshal(a)
	copy := &AuthProvider{}
	json.Unmarshal(data, copy)
	return copy
}

type AuthProviderSpec struct {
	DisplayName string                 `json:"displayName"`
	Enabled     bool                   `json:"enabled"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

func NewAuthProvider(name string) *AuthProvider {
	return &AuthProvider{
		BaseExtension: resource.BaseExtension{
			APIVersion: AuthProviderVersion,
			Kind:       AuthProviderKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}
