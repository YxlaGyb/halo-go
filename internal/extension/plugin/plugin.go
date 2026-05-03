package plugin

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	PluginGroup   = "plugin.halo.run"
	PluginVersion = "v1alpha1"
	PluginKind    = "Plugin"
)

type Plugin struct {
	APIVersion string                `json:"apiVersion"`
	Kind       string                `json:"kind"`
	Metadata   *resource.ObjectMeta  `json:"metadata"`
	Spec       PluginSpec            `json:"spec"`
	Status     *PluginStatus         `json:"status,omitempty"`
}

func (p *Plugin) GetAPIVersion() string {
	return PluginGroup + "/" + PluginVersion
}

func (p *Plugin) GetKind() string {
	return PluginKind
}

func (p *Plugin) GetMetadata() *resource.ObjectMeta {
	if p.Metadata == nil {
		p.Metadata = &resource.ObjectMeta{}
	}
	return p.Metadata
}

func (p *Plugin) SetMetadata(meta *resource.ObjectMeta) {
	p.Metadata = meta
}

func (p *Plugin) DeepCopy() resource.Extension {
	data, _ := json.Marshal(p)
	copy := &Plugin{}
	json.Unmarshal(data, copy)
	return copy
}

func (p *Plugin) GetGroupVersionKind() resource.GroupVersionKind {
	return resource.GroupVersionKind{
		Group:   PluginGroup,
		Version: PluginVersion,
		Kind:    PluginKind,
	}
}

type PluginSpec struct {
	DisplayName        string            `json:"displayName"`
	Version            string            `json:"version"`
	Author             string            `json:"author,omitempty"`
	Description        string            `json:"description,omitempty"`
	Logo               string            `json:"logo,omitempty"`
	Website            string            `json:"website,omitempty"`
	Repo               string            `json:"repo,omitempty"`
	Requires           string            `json:"requires,omitempty"`
	Enabled            bool              `json:"enabled"`
	ConfigMapName      string            `json:"configMapName,omitempty"`
	SettingName        string            `json:"settingName,omitempty"`
	PluginDependencies map[string]string `json:"pluginDependencies,omitempty"`
}

type PluginStatus struct {
	Phase string `json:"phase,omitempty"`
}

func NewPlugin(name string) *Plugin {
	return &Plugin{
		APIVersion: PluginGroup + "/" + PluginVersion,
		Kind:       PluginKind,
		Metadata: &resource.ObjectMeta{
			Name:              name,
			CreationTimestamp: time.Now(),
			Labels:            make(map[string]string),
		},
	}
}
