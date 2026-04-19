package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type PolicyTemplate struct {
	APIVersion string               `json:"apiVersion"`
	Kind       string               `json:"kind"`
	Metadata   PolicyTemplateMeta   `json:"metadata"`
	Spec       PolicyTemplateSpec   `json:"spec"`
}

type PolicyTemplateMeta struct {
	Name              string `json:"name"`
	CreationTimestamp string `json:"creationTimestamp,omitempty"`
}

type PolicyTemplateSpec struct {
	DisplayName string `json:"displayName"`
	SettingName string `json:"settingName"`
}

func ListPolicyTemplates(c *gin.Context) {
	templates := []PolicyTemplate{
		{
			APIVersion: "storage.halo.run/v1alpha1",
			Kind:       "PolicyTemplate",
			Metadata: PolicyTemplateMeta{
				Name:              "local",
				CreationTimestamp: time.Now().Format(time.RFC3339),
			},
			Spec: PolicyTemplateSpec{
				DisplayName: "本地存储",
				SettingName: "policy-setting-local",
			},
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "storage.halo.run/v1alpha1",
		"kind":       "PolicyTemplateList",
		"items":      templates,
		"total":      len(templates),
	})
}

func GetPolicyTemplate(c *gin.Context) {
	name := c.Param("name")

	c.JSON(http.StatusOK, PolicyTemplate{
		APIVersion: "storage.halo.run/v1alpha1",
		Kind:       "PolicyTemplate",
		Metadata: PolicyTemplateMeta{
			Name:              name,
			CreationTimestamp: time.Now().Format(time.RFC3339),
		},
		Spec: PolicyTemplateSpec{
			DisplayName: "本地存储",
			SettingName: "policy-setting-local",
		},
	})
}
