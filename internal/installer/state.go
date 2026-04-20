package installer

import (
	"context"

	"openolah/internal/extension/resource"
	"openolah/internal/extension/settings"
)

const SystemInitializedKey = "system_initialized"

type StateManager struct {
	client resource.ExtensionClient
}

func NewStateManager(client resource.ExtensionClient) *StateManager {
	return &StateManager{client: client}
}

func (s *StateManager) IsInitialized() bool {
	ctx := context.Background()
	cm, err := s.getConfigMap(ctx, SystemInitializedKey)
	if err != nil {
		return false
	}
	if cm.Data == nil {
		return false
	}
	return cm.Data["value"] == "true"
}

func (s *StateManager) SetInitialized() error {
	ctx := context.Background()
	cm, err := s.getConfigMap(ctx, SystemInitializedKey)
	if err != nil {
		newCm := settings.NewConfigMap(SystemInitializedKey)
		newCm.Data = map[string]string{"value": "true"}
		return s.client.Create(ctx, newCm)
	}
	
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	cm.Data["value"] = "true"
	return s.client.Update(ctx, cm)
}

func (s *StateManager) getConfigMap(ctx context.Context, name string) (*settings.ConfigMap, error) {
	cm := &settings.ConfigMap{}
	err := s.client.Get(ctx, name, cm)
	if err != nil {
		return nil, err
	}
	return cm, nil
}
