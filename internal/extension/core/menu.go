package core

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	MenuGroup    = ""
	MenuVersion  = "v1alpha1"
	MenuKind     = "Menu"
	MenuPlural   = "menus"
	MenuSingular = "menu"
)

type Menu struct {
	resource.BaseExtension `json:",inline"`
	Spec MenuSpec `json:"spec"`
}

func (m *Menu) DeepCopy() resource.Extension {
	data, _ := json.Marshal(m)
	copy := &Menu{}
	json.Unmarshal(data, copy)
	return copy
}

type MenuSpec struct {
	DisplayName string     `json:"displayName"`
	MenuItems   []MenuItem `json:"menuItems,omitempty"`
}

type MenuItem struct {
	Name       string     `json:"name"`
	DisplayName string    `json:"displayName"`
	Href       string     `json:"href,omitempty"`
	Target     string     `json:"target,omitempty"`
	Priority   int        `json:"priority"`
	Children   []MenuItem `json:"children,omitempty"`
}

func NewMenu(name string) *Menu {
	return &Menu{
		BaseExtension: resource.BaseExtension{
			APIVersion: MenuVersion,
			Kind:       MenuKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}
