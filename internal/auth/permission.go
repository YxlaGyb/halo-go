package auth

type Permission struct {
	Resource string   `json:"resource"`
	Action   string   `json:"action"`
	Scopes   []string `json:"scopes,omitempty"`
}

type PermissionChecker interface {
	CheckPermission(userID uint, permission *Permission) (bool, error)
	GetUserPermissions(userID uint) ([]Permission, error)
}

const (
	ActionCreate = "create"
	ActionRead   = "read"
	ActionUpdate = "update"
	ActionDelete = "delete"

	ScopeAll    = "*"
	ScopeOwn    = "own"
	ScopeTenant = "tenant"
)

type Resource string

const (
	ResourcePost     Resource = "post"
	ResourcePage     Resource = "page"
	ResourceMedia    Resource = "media"
	ResourceCategory Resource = "category"
	ResourceTag      Resource = "tag"
	ResourceUser     Resource = "user"
	ResourceRole     Resource = "role"
	ResourceSetting  Resource = "setting"
)

func NewPermission(resource Resource, action string, scopes ...string) *Permission {
	p := &Permission{
		Resource: string(resource),
		Action:   action,
	}
	if len(scopes) > 0 {
		p.Scopes = scopes
	} else {
		p.Scopes = []string{ScopeOwn}
	}
	return p
}

func (p *Permission) Match(permissions []Permission) bool {
	for _, perm := range permissions {
		if perm.Resource == p.Resource || perm.Resource == ScopeAll {
			if perm.Action == p.Action || perm.Action == ScopeAll {
				for _, scope := range p.Scopes {
					for _, permScope := range perm.Scopes {
						if permScope == scope || permScope == ScopeAll {
							return true
						}
					}
				}
			}
		}
	}
	return false
}
