package shared

import (
	"context"

	"openolah/internal/extension/settings"
)

func GetConfigMap(ctx context.Context, name string) (*settings.ConfigMap, error) {
	cm := settings.NewConfigMap(name)
	if err := ExtClient.Get(ctx, name, cm); err != nil {
		return nil, err
	}
	return cm, nil
}

func CreateConfigMap(ctx context.Context, name string, data map[string]string) (*settings.ConfigMap, error) {
	cm := settings.NewConfigMap(name)
	cm.Data = data
	if err := ExtClient.Create(ctx, cm); err != nil {
		return nil, err
	}
	return cm, nil
}

func UpdateConfigMap(ctx context.Context, cm *settings.ConfigMap) error {
	return ExtClient.Update(ctx, cm)
}
