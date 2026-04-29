package resource

import (
	"fmt"
	"reflect"
	"sync"
)

type GroupVersionKind struct {
	Group   string `json:"group"`
	Version string `json:"version"`
	Kind    string `json:"kind"`
}

func (gvk GroupVersionKind) String() string {
	if gvk.Group == "" {
		return fmt.Sprintf("%s/%s", gvk.Version, gvk.Kind)
	}
	return fmt.Sprintf("%s/%s/%s", gvk.Group, gvk.Version, gvk.Kind)
}

func (gvk GroupVersionKind) GroupVersion() string {
	if gvk.Group == "" {
		return gvk.Version
	}
	return fmt.Sprintf("%s/%s", gvk.Group, gvk.Version)
}

type Scheme struct {
	gvk      GroupVersionKind
	plural   string
	singular string
	typeOf   reflect.Type
}

func NewScheme(gvk GroupVersionKind, plural, singular string, typeOf reflect.Type) *Scheme {
	return &Scheme{
		gvk:      gvk,
		plural:   plural,
		singular: singular,
		typeOf:   typeOf,
	}
}

func (s *Scheme) GroupVersionKind() GroupVersionKind {
	return s.gvk
}

func (s *Scheme) Plural() string {
	return s.plural
}

func (s *Scheme) Singular() string {
	return s.singular
}

func (s *Scheme) Type() reflect.Type {
	return s.typeOf
}

func (s *Scheme) NewInstance() (Extension, error) {
	value := reflect.New(s.typeOf)
	ext, ok := value.Interface().(Extension)
	if !ok {
		return nil, fmt.Errorf("type %s does not implement Extension interface", s.typeOf.Name())
	}
	return ext, nil
}

type SchemeManager struct {
	mu     sync.RWMutex
	schemes map[GroupVersionKind]*Scheme
	byName map[string]*Scheme
}

func NewSchemeManager() *SchemeManager {
	return &SchemeManager{
		schemes: make(map[GroupVersionKind]*Scheme),
		byName:  make(map[string]*Scheme),
	}
}

func (m *SchemeManager) Register(scheme *Scheme) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	gvk := scheme.GroupVersionKind()
	if _, exists := m.schemes[gvk]; exists {
		return fmt.Errorf("scheme for %s already registered", gvk)
	}

	m.schemes[gvk] = scheme
	m.byName[gvk.Kind] = scheme
	m.byName[scheme.Plural()] = scheme
	m.byName[scheme.Singular()] = scheme

	return nil
}

func (m *SchemeManager) Get(gvk GroupVersionKind) (*Scheme, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	scheme, ok := m.schemes[gvk]
	return scheme, ok
}

func (m *SchemeManager) GetByKind(kind string) (*Scheme, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	scheme, ok := m.byName[kind]
	return scheme, ok
}

func (m *SchemeManager) GetByPlural(plural string) (*Scheme, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	scheme, ok := m.byName[plural]
	return scheme, ok
}

func (m *SchemeManager) All() []*Scheme {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*Scheme, 0, len(m.schemes))
	for _, scheme := range m.schemes {
		result = append(result, scheme)
	}
	return result
}

func (m *SchemeManager) NewInstance(gvk GroupVersionKind) (Extension, error) {
	scheme, ok := m.Get(gvk)
	if !ok {
		return nil, fmt.Errorf("scheme for %s not found", gvk)
	}
	return scheme.NewInstance()
}
