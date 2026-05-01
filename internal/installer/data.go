package installer

import (
	_ "embed"

	"gopkg.in/yaml.v3"

	"openolah/internal/extension/security"
)

//go:embed roles.yaml
var rolesYAML []byte

type RoleDefinition struct {
	Name           string                `yaml:"name"`
	DisplayName    string                `yaml:"displayName"`
	SystemReserved bool                  `yaml:"systemReserved"`
	Rules          []security.PolicyRule `yaml:"rules"`
	UIPermissions  []string              `yaml:"uiPermissions"`
}

type RolesConfig struct {
	Roles []RoleDefinition `yaml:"roles"`
}

func loadRoleDefinitions() ([]RoleDefinition, error) {
	var config RolesConfig
	if err := yaml.Unmarshal(rolesYAML, &config); err != nil {
		return nil, err
	}
	return config.Roles, nil
}
