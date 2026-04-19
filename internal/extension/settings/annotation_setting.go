package settings

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	AnnotationSettingGroup    = ""
	AnnotationSettingVersion  = "v1alpha1"
	AnnotationSettingKind     = "AnnotationSetting"
	AnnotationSettingPlural   = "annotationsettings"
	AnnotationSettingSingular = "annotationsetting"
)

type AnnotationSetting struct {
	resource.BaseExtension `json:",inline"`
	Spec AnnotationSettingSpec `json:"spec"`
}

func (a *AnnotationSetting) DeepCopy() resource.Extension {
	data, _ := json.Marshal(a)
	copy := &AnnotationSetting{}
	json.Unmarshal(data, copy)
	return copy
}

type AnnotationSettingSpec struct {
	TargetRef TargetRef `json:"targetRef"`
	Forms     []AnnotationForm `json:"forms,omitempty"`
}

type TargetRef struct {
	Group string `json:"group,omitempty"`
	Kind  string `json:"kind"`
}

type AnnotationForm struct {
	Group       string        `json:"group"`
	Label       string        `json:"label"`
	ValueSchema ValueSchema   `json:"valueSchema"`
}

func NewAnnotationSetting(name string) *AnnotationSetting {
	return &AnnotationSetting{
		BaseExtension: resource.BaseExtension{
			APIVersion: AnnotationSettingVersion,
			Kind:       AnnotationSettingKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}
