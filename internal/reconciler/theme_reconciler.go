package reconciler

import (
	"context"
	"fmt"
	"log"
	"time"
)

type ThemeState string

const (
	ThemeStateActive   ThemeState = "ACTIVE"
	ThemeStateInactive ThemeState = "INACTIVE"
	ThemeStateError    ThemeState = "ERROR"
)

type ThemeStatus struct {
	Name        string
	Version     string
	Path        string
	State       ThemeState
	IsActive    bool
	InstalledAt time.Time
	UpdatedAt   time.Time
	ErrorMsg    string
}

type ThemeReconciler struct {
	manager  ThemeManager
	store    ThemeStore
	interval time.Duration
}

type ThemeManager interface {
	GetTheme(name string) (interface{}, error)
	ActivateTheme(name string) error
	DeactivateTheme(name string) error
	ValidateTheme(name string) error
}

type ThemeStore interface {
	GetAll(ctx context.Context) ([]ThemeStatus, error)
	GetActive(ctx context.Context) (*ThemeStatus, error)
	UpdateStatus(ctx context.Context, theme ThemeStatus) error
}

func NewThemeReconciler(manager ThemeManager, store ThemeStore, interval time.Duration) *ThemeReconciler {
	return &ThemeReconciler{
		manager:  manager,
		store:    store,
		interval: interval,
	}
}

func (r *ThemeReconciler) Name() string {
	return "theme"
}

func (r *ThemeReconciler) Reconcile(ctx context.Context) error {
	themes, err := r.store.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get themes: %w", err)
	}

	log.Printf("Reconciling %d themes", len(themes))

	activeTheme, err := r.store.GetActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active theme: %w", err)
	}

	for _, theme := range themes {
		if err := r.reconcileTheme(ctx, theme, activeTheme); err != nil {
			log.Printf("Failed to reconcile theme %s: %v", theme.Name, err)
			continue
		}
	}

	return nil
}

func (r *ThemeReconciler) reconcileTheme(ctx context.Context, theme ThemeStatus, activeTheme *ThemeStatus) error {
	if theme.State == ThemeStateError {
		if err := r.manager.ValidateTheme(theme.Name); err != nil {
			log.Printf("Theme %s validation failed: %v", theme.Name, err)
			return nil
		}
		theme.State = ThemeStateInactive
		theme.ErrorMsg = ""
	}

	if activeTheme != nil && theme.Name == activeTheme.Name && !theme.IsActive {
		if err := r.manager.ActivateTheme(theme.Name); err != nil {
			theme.State = ThemeStateError
			theme.ErrorMsg = err.Error()
		} else {
			theme.State = ThemeStateActive
			theme.IsActive = true
		}
		theme.UpdatedAt = time.Now()
		return r.store.UpdateStatus(ctx, theme)
	}

	if theme.IsActive && (activeTheme == nil || theme.Name != activeTheme.Name) {
		if err := r.manager.DeactivateTheme(theme.Name); err != nil {
			log.Printf("Warning: failed to deactivate theme %s: %v", theme.Name, err)
		}
		theme.IsActive = false
		theme.State = ThemeStateInactive
		theme.UpdatedAt = time.Now()
		return r.store.UpdateStatus(ctx, theme)
	}

	return nil
}

func (r *ThemeReconciler) ReconcileOne(ctx context.Context, name string) error {
	themes, err := r.store.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get themes: %w", err)
	}

	activeTheme, err := r.store.GetActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active theme: %w", err)
	}

	for _, theme := range themes {
		if theme.Name == name {
			return r.reconcileTheme(ctx, theme, activeTheme)
		}
	}

	return fmt.Errorf("theme not found: %s", name)
}

func (r *ThemeReconciler) HandleThemeEvent(ctx context.Context, event ReconcileEvent) error {
	switch event.Type {
	case EventTypeCreate:
		return r.handleThemeInstall(ctx, event)
	case EventTypeUpdate:
		return r.handleThemeUpdate(ctx, event)
	case EventTypeDelete:
		return r.handleThemeUninstall(ctx, event)
	}
	return nil
}

func (r *ThemeReconciler) handleThemeInstall(ctx context.Context, event ReconcileEvent) error {
	theme, ok := event.Data.(ThemeStatus)
	if !ok {
		return fmt.Errorf("invalid theme data")
	}

	if err := r.manager.ValidateTheme(theme.Name); err != nil {
		theme.State = ThemeStateError
		theme.ErrorMsg = err.Error()
	} else {
		theme.State = ThemeStateInactive
	}

	theme.InstalledAt = time.Now()
	theme.UpdatedAt = time.Now()

	return r.store.UpdateStatus(ctx, theme)
}

func (r *ThemeReconciler) handleThemeUpdate(ctx context.Context, event ReconcileEvent) error {
	theme, ok := event.Data.(ThemeStatus)
	if !ok {
		return fmt.Errorf("invalid theme data")
	}

	if err := r.manager.ValidateTheme(theme.Name); err != nil {
		theme.State = ThemeStateError
		theme.ErrorMsg = err.Error()
	}

	theme.UpdatedAt = time.Now()

	return r.store.UpdateStatus(ctx, theme)
}

func (r *ThemeReconciler) handleThemeUninstall(ctx context.Context, event ReconcileEvent) error {
	themeName, ok := event.Data.(string)
	if !ok {
		return fmt.Errorf("invalid theme name")
	}

	themes, err := r.store.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get themes: %w", err)
	}

	for _, theme := range themes {
		if theme.Name == themeName && theme.IsActive {
			return fmt.Errorf("cannot uninstall active theme")
		}
	}

	if err := r.manager.DeactivateTheme(themeName); err != nil {
		log.Printf("Warning: failed to deactivate theme %s during uninstall: %v", themeName, err)
	}

	return nil
}

func (r *ThemeReconciler) SetActiveTheme(ctx context.Context, name string) error {
	themes, err := r.store.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get themes: %w", err)
	}

	for _, theme := range themes {
		if theme.Name == name {
			if err := r.manager.ActivateTheme(theme.Name); err != nil {
				theme.State = ThemeStateError
				theme.ErrorMsg = err.Error()
				return err
			}
			theme.IsActive = true
			theme.State = ThemeStateActive
			theme.UpdatedAt = time.Now()
			return r.store.UpdateStatus(ctx, theme)
		}
	}

	return fmt.Errorf("theme not found: %s", name)
}
