package settings

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	SettingGroup    = ""
	SettingVersion  = "v1alpha1"
	SettingKind     = "Setting"
	SettingPlural   = "settings"
	SettingSingular = "setting"
)

type Setting struct {
	resource.BaseExtension `json:",inline"`
	Spec SettingSpec `json:"spec"`
}

func (s *Setting) DeepCopy() resource.Extension {
	data, _ := json.Marshal(s)
	copy := &Setting{}
	json.Unmarshal(data, copy)
	return copy
}

type SettingSpec struct {
	Forms []SettingForm `json:"forms,omitempty"`
}

type SettingForm struct {
	Group       string        `json:"group"`
	Label       string        `json:"label"`
	ValueSchema ValueSchema   `json:"valueSchema"`
}

type ValueSchema struct {
	Type       string                   `json:"type,omitempty"`
	Properties map[string]PropertySchema `json:"properties,omitempty"`
	Required   []string                 `json:"required,omitempty"`
}

type PropertySchema struct {
	Type        string `json:"type,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Default     interface{} `json:"default,omitempty"`
}

func NewSetting(name string) *Setting {
	return &Setting{
		BaseExtension: resource.BaseExtension{
			APIVersion: SettingVersion,
			Kind:       SettingKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}
