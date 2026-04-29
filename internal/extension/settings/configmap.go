package settings

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	ConfigMapGroup    = ""
	ConfigMapVersion  = "v1alpha1"
	ConfigMapKind     = "ConfigMap"
	ConfigMapPlural   = "configmaps"
	ConfigMapSingular = "configmap"
)

type ConfigMap struct {
	resource.BaseExtension `json:",inline"`
	Data map[string]string `json:"data,omitempty"`
}

func (c *ConfigMap) DeepCopy() resource.Extension {
	data, _ := json.Marshal(c)
	copy := &ConfigMap{}
	json.Unmarshal(data, copy)
	return copy
}

func NewConfigMap(name string) *ConfigMap {
	return &ConfigMap{
		BaseExtension: resource.BaseExtension{
			APIVersion: ConfigMapVersion,
			Kind:       ConfigMapKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
		Data: make(map[string]string),
	}
}
