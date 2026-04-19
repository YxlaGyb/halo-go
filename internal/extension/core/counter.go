package core

import (
	"encoding/json"

	"openolah/internal/extension/resource"
)

const (
	CounterGroup    = ""
	CounterVersion  = "v1alpha1"
	CounterKind     = "Counter"
	CounterPlural   = "counters"
	CounterSingular = "counter"
)

type Counter struct {
	resource.BaseExtension `json:",inline"`
	Spec CounterSpec `json:"spec"`
}

func (c *Counter) DeepCopy() resource.Extension {
	data, _ := json.Marshal(c)
	copy := &Counter{}
	json.Unmarshal(data, copy)
	return copy
}

type CounterSpec struct {
	Visit int64 `json:"visit"`
	Upvote int64 `json:"upvote"`
	Downvote int64 `json:"downvote"`
	TotalComment int64 `json:"totalComment"`
	ApprovedComment int64 `json:"approvedComment"`
}

func NewCounter(name string) *Counter {
	return &Counter{
		BaseExtension: resource.BaseExtension{
			APIVersion: CounterVersion,
			Kind:       CounterKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}
