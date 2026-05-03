package console

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PersonalAccessToken struct {
	APIVersion string                 `json:"apiVersion"`
	Kind       string                 `json:"kind"`
	Metadata   *PATMetadata           `json:"metadata"`
	Spec       *PersonalAccessTokenSpec `json:"spec"`
}

type PATMetadata struct {
	Name              string    `json:"name"`
	CreationTimestamp time.Time `json:"creationTimestamp"`
}

type PersonalAccessTokenSpec struct {
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	Revoked     bool       `json:"revoked"`
}

func ListPATs(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func CreatePAT(c *gin.Context) {
	var req struct {
		Spec struct {
			Name        string     `json:"name"`
			Description string     `json:"description"`
			ExpiresAt   *time.Time `json:"expiresAt"`
		} `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token := &PersonalAccessToken{
		APIVersion: "uc.api.security.halo.run/v1alpha1",
		Kind:       "PersonalAccessToken",
		Metadata: &PATMetadata{
			Name:              uuid.New().String(),
			CreationTimestamp: time.Now(),
		},
		Spec: &PersonalAccessTokenSpec{
			Name:        req.Spec.Name,
			Description: req.Spec.Description,
			ExpiresAt:   req.Spec.ExpiresAt,
			CreatedAt:   time.Now(),
			Revoked:     false,
		},
	}

	c.JSON(http.StatusOK, token)
}

func GetPAT(c *gin.Context) {
	name := c.Param("name")
	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "uc.api.security.halo.run/v1alpha1",
		"kind":       "PersonalAccessToken",
		"metadata": gin.H{
			"name":              name,
			"creationTimestamp": time.Now(),
		},
		"spec": gin.H{
			"name":      name,
			"createdAt": time.Now(),
			"revoked":   false,
		},
	})
}

func RevokePAT(c *gin.Context) {
	c.Status(http.StatusOK)
}

func RestorePAT(c *gin.Context) {
	c.Status(http.StatusOK)
}

func DeletePAT(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
