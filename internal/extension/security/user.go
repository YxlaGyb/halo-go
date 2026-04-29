package security

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	UserGroup    = ""
	UserVersion  = "v1alpha1"
	UserKind     = "User"
	UserPlural   = "users"
	UserSingular = "user"
)

type User struct {
	resource.BaseExtension `json:",inline"`
	Spec   UserSpec   `json:"spec"`
	Status UserStatus `json:"status,omitempty"`
}

func (u *User) DeepCopy() resource.Extension {
	data, _ := json.Marshal(u)
	copy := &User{}
	json.Unmarshal(data, copy)
	return copy
}

type UserSpec struct {
	DisplayName      string    `json:"displayName,omitempty"`
	Avatar           string    `json:"avatar,omitempty"`
	Email            string    `json:"email,omitempty"`
	Phone            string    `json:"phone,omitempty"`
	Password         string    `json:"password,omitempty"`
	Bio              string    `json:"bio,omitempty"`
	Disabled         bool      `json:"disabled"`
	LoginHistory     []LoginHistory `json:"loginHistory,omitempty"`
	TwoFactorEnabled bool      `json:"twoFactorEnabled"`
	TotpEncrypted    string    `json:"totpEncrypted,omitempty"`
}

type UserStatus struct {
	LastLoginAt    *time.Time `json:"lastLoginAt,omitempty"`
	PasswordChangedAt *time.Time `json:"passwordChangedAt,omitempty"`
}

type LoginHistory struct {
	LoginAt   time.Time `json:"loginAt"`
	IP        string    `json:"ip,omitempty"`
	UserAgent string    `json:"userAgent,omitempty"`
}

func NewUser(name string) *User {
	return &User{
		BaseExtension: resource.BaseExtension{
			APIVersion: UserVersion,
			Kind:       UserKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}

const (
	UserLabelEmailVerified = "halo.run/email-verified"
	UserLabelHidden        = "halo.run/hidden"
)

func (u *User) IsEmailVerified() bool {
	labels := u.Metadata.GetLabels()
	if val, ok := labels[UserLabelEmailVerified]; ok {
		return val == "true"
	}
	return false
}

func (u *User) SetEmailVerified(verified bool) {
	labels := u.Metadata.GetLabels()
	if verified {
		labels[UserLabelEmailVerified] = "true"
	} else {
		delete(labels, UserLabelEmailVerified)
	}
}
