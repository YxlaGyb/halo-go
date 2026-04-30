package handlers

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Policy struct {
	APIVersion string         `json:"apiVersion"`
	Kind       string         `json:"kind"`
	Metadata   PolicyMetadata `json:"metadata"`
	Spec       PolicySpec     `json:"spec"`
}

type PolicyMetadata struct {
	Name              string            `json:"name"`
	CreationTimestamp string            `json:"creationTimestamp,omitempty"`
	Finalizers        []string          `json:"finalizers,omitempty"`
	Labels            map[string]string `json:"labels,omitempty"`
}

type PolicySpec struct {
	DisplayName     string                 `json:"displayName"`
	TemplateName    string                 `json:"templateName"`
	ConfigMapName   string                 `json:"configMapName"`
	SettingName     string                 `json:"settingName"`
	Config          map[string]interface{} `json:"config,omitempty"`
}

var (
	policyConfigs     = make(map[string]map[string]interface{})
	policyConfigsLock sync.RWMutex

	SYSTEM_PROTECTION = "system-protection"
)

func ListPolicies(c *gin.Context) {
	policies := []Policy{
		{
			APIVersion: "storage.halo.run/v1alpha1",
			Kind:       "Policy",
			Metadata: PolicyMetadata{
				Name:              "default",
				CreationTimestamp: time.Now().Format(time.RFC3339),
				Finalizers:        []string{SYSTEM_PROTECTION},
			},
			Spec: PolicySpec{
				DisplayName:   "本地存储",
				TemplateName:  "local",
				ConfigMapName: "policy-config-default",
				SettingName:   "policy-setting-local",
			},
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"apiVersion": "storage.halo.run/v1alpha1",
		"kind":       "PolicyList",
		"items":      policies,
		"total":      len(policies),
	})
}

func GetPolicy(c *gin.Context) {
	name := c.Param("name")

	isSystemReserved := name == "default"
	var finalizers []string
	if isSystemReserved {
		finalizers = []string{SYSTEM_PROTECTION}
	}

	c.JSON(http.StatusOK, Policy{
		APIVersion: "storage.halo.run/v1alpha1",
		Kind:       "Policy",
		Metadata: PolicyMetadata{
			Name:              name,
			CreationTimestamp: time.Now().Format(time.RFC3339),
			Finalizers:        finalizers,
		},
		Spec: PolicySpec{
			DisplayName:   "本地存储",
			TemplateName:  "local",
			ConfigMapName: "policy-config-" + name,
			SettingName:   "policy-setting-local",
		},
	})
}

func CreatePolicy(c *gin.Context) {
	var req Policy
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.APIVersion = "storage.halo.run/v1alpha1"
	req.Kind = "Policy"
	req.Metadata.CreationTimestamp = time.Now().Format(time.RFC3339)

	c.JSON(http.StatusOK, req)
}

func UpdatePolicy(c *gin.Context) {
	name := c.Param("name")

	var req Policy
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.APIVersion = "storage.halo.run/v1alpha1"
	req.Kind = "Policy"
	req.Metadata.Name = name

	c.JSON(http.StatusOK, req)
}

func DeletePolicy(c *gin.Context) {
	name := c.Param("name")

	if name == "default" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Cannot delete system reserved policy",
		})
		return
	}

	c.Status(http.StatusNoContent)
}

func PatchPolicy(c *gin.Context) {
	name := c.Param("name")

	var patches []struct {
		Op    string      `json:"op"`
		Path  string      `json:"path"`
		Value interface{} `json:"value"`
	}
	if err := c.ShouldBindJSON(&patches); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isSystemReserved := name == "default"
	var finalizers []string
	if isSystemReserved {
		finalizers = []string{SYSTEM_PROTECTION}
	}

	c.JSON(http.StatusOK, Policy{
		APIVersion: "storage.halo.run/v1alpha1",
		Kind:       "Policy",
		Metadata: PolicyMetadata{
			Name:              name,
			CreationTimestamp: time.Now().Format(time.RFC3339),
			Finalizers:        finalizers,
		},
		Spec: PolicySpec{
			DisplayName:   "本地存储",
			TemplateName:  "local",
			ConfigMapName: "policy-config-" + name,
			SettingName:   "policy-setting-local",
		},
	})
}

func GetPolicyConfig(c *gin.Context) {
	name := c.Param("name")
	group := c.Param("group")

	policyConfigsLock.RLock()
	defer policyConfigsLock.RUnlock()

	key := name + "/" + group
	if config, ok := policyConfigs[key]; ok {
		c.JSON(http.StatusOK, config)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"location": "./data/uploads",
	})
}

func UpdatePolicyConfig(c *gin.Context) {
	name := c.Param("name")
	group := c.Param("group")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	policyConfigsLock.Lock()
	key := name + "/" + group
	policyConfigs[key] = req
	policyConfigsLock.Unlock()

	c.Status(http.StatusNoContent)
}
