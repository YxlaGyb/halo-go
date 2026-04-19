package reconciler

import (
	"context"
	"fmt"
	"log"
	"time"
)

type PluginState string

const (
	PluginStateInstalled   PluginState = "INSTALLED"
	PluginStateEnabled     PluginState = "ENABLED"
	PluginStateDisabled    PluginState = "DISABLED"
	PluginStateUninstalled PluginState = "UNINSTALLED"
	PluginStateError       PluginState = "ERROR"
)

type PluginStatus struct {
	Name        string
	Version     string
	State       PluginState
	Enabled     bool
	InstalledAt time.Time
	UpdatedAt   time.Time
	ErrorMsg    string
}

type PluginReconciler struct {
	manager  PluginManager
	store    PluginStore
	interval time.Duration
}

type PluginManager interface {
	GetPlugin(name string) (interface{}, error)
	EnablePlugin(name string) error
	DisablePlugin(name string) error
}

type PluginStore interface {
	GetAll(ctx context.Context) ([]PluginStatus, error)
	UpdateStatus(ctx context.Context, plugin PluginStatus) error
}

func NewPluginReconciler(manager PluginManager, store PluginStore, interval time.Duration) *PluginReconciler {
	return &PluginReconciler{
		manager:  manager,
		store:    store,
		interval: interval,
	}
}

func (r *PluginReconciler) Name() string {
	return "plugin"
}

func (r *PluginReconciler) Reconcile(ctx context.Context) error {
	plugins, err := r.store.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get plugins: %w", err)
	}

	log.Printf("Reconciling %d plugins", len(plugins))

	for _, plugin := range plugins {
		if err := r.reconcilePlugin(ctx, plugin); err != nil {
			log.Printf("Failed to reconcile plugin %s: %v", plugin.Name, err)
			continue
		}
	}

	return nil
}

func (r *PluginReconciler) reconcilePlugin(ctx context.Context, plugin PluginStatus) error {
	expectedState := PluginStateEnabled
	if !plugin.Enabled {
		expectedState = PluginStateDisabled
	}

	if plugin.State == expectedState {
		return nil
	}

	switch plugin.State {
	case PluginStateInstalled:
		if plugin.Enabled {
			if err := r.manager.EnablePlugin(plugin.Name); err != nil {
				return fmt.Errorf("failed to enable plugin: %w", err)
			}
			log.Printf("Enabled plugin: %s", plugin.Name)
		}
	case PluginStateDisabled:
		if plugin.Enabled {
			if err := r.manager.EnablePlugin(plugin.Name); err != nil {
				return fmt.Errorf("failed to enable plugin: %w", err)
			}
			log.Printf("Enabled plugin: %s", plugin.Name)
		}
	case PluginStateError:
		log.Printf("Plugin %s is in error state: %s", plugin.Name, plugin.ErrorMsg)
	}

	plugin.State = expectedState
	plugin.UpdatedAt = time.Now()

	if err := r.store.UpdateStatus(ctx, plugin); err != nil {
		return fmt.Errorf("failed to update plugin status: %w", err)
	}

	return nil
}

func (r *PluginReconciler) ReconcileOne(ctx context.Context, name string) error {
	plugins, err := r.store.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get plugins: %w", err)
	}

	for _, plugin := range plugins {
		if plugin.Name == name {
			return r.reconcilePlugin(ctx, plugin)
		}
	}

	return fmt.Errorf("plugin not found: %s", name)
}

func (r *PluginReconciler) HandlePluginEvent(ctx context.Context, event ReconcileEvent) error {
	switch event.Type {
	case EventTypeCreate:
		return r.handlePluginInstall(ctx, event)
	case EventTypeUpdate:
		return r.handlePluginUpdate(ctx, event)
	case EventTypeDelete:
		return r.handlePluginUninstall(ctx, event)
	}
	return nil
}

func (r *PluginReconciler) handlePluginInstall(ctx context.Context, event ReconcileEvent) error {
	plugin, ok := event.Data.(PluginStatus)
	if !ok {
		return fmt.Errorf("invalid plugin data")
	}

	if err := r.manager.EnablePlugin(plugin.Name); err != nil {
		plugin.State = PluginStateError
		plugin.ErrorMsg = err.Error()
	} else {
		plugin.State = PluginStateEnabled
		plugin.Enabled = true
	}

	plugin.InstalledAt = time.Now()
	plugin.UpdatedAt = time.Now()

	return r.store.UpdateStatus(ctx, plugin)
}

func (r *PluginReconciler) handlePluginUpdate(ctx context.Context, event ReconcileEvent) error {
	plugin, ok := event.Data.(PluginStatus)
	if !ok {
		return fmt.Errorf("invalid plugin data")
	}

	plugin.UpdatedAt = time.Now()

	return r.store.UpdateStatus(ctx, plugin)
}

func (r *PluginReconciler) handlePluginUninstall(ctx context.Context, event ReconcileEvent) error {
	pluginName, ok := event.Data.(string)
	if !ok {
		return fmt.Errorf("invalid plugin name")
	}

	if err := r.manager.DisablePlugin(pluginName); err != nil {
		log.Printf("Warning: failed to disable plugin %s during uninstall: %v", pluginName, err)
	}

	return nil
}
