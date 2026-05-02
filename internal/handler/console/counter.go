package console

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openolah/internal/extension/core"
	"openolah/internal/extension/resource"
	"openolah/internal/handler/shared"
)

func ListCounters(c *gin.Context) {
	opts := resource.ListOptions{
		Page:     shared.ParseIntQuery(c, "page", 1),
		PageSize: shared.ParseIntQuery(c, "size", 100),
	}

	gvk := resource.GroupVersionKind{
		Group:   core.CounterGroup,
		Version: core.CounterVersion,
		Kind:    core.CounterKind,
	}

	exts, err := shared.ListExtensions(c.Request.Context(), gvk, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]interface{}, len(exts))
	for i, ext := range exts {
		if counter, ok := ext.(*core.Counter); ok {
			items[i] = convertCounterToHaloFormat(*counter)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func GetCounter(c *gin.Context) {
	name := c.Param("name")

	counter := &core.Counter{}
	if err := shared.GetExtension(c.Request.Context(), name, counter); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "counter not found"})
		return
	}

	c.JSON(http.StatusOK, convertCounterToHaloFormat(*counter))
}

func CreateCounter(c *gin.Context) {
	var req struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Spec core.CounterSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	name := req.Metadata.Name
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	counter := core.NewCounter(name)
	counter.Spec = req.Spec

	if err := shared.CreateExtension(c.Request.Context(), counter); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, convertCounterToHaloFormat(*counter))
}

func UpdateCounter(c *gin.Context) {
	name := c.Param("name")

	counter := &core.Counter{}
	if err := shared.GetExtension(c.Request.Context(), name, counter); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "counter not found"})
		return
	}

	var req struct {
		Spec core.CounterSpec `json:"spec"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	counter.Spec = req.Spec

	if err := shared.UpdateExtension(c.Request.Context(), counter); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, convertCounterToHaloFormat(*counter))
}

func DeleteCounter(c *gin.Context) {
	name := c.Param("name")

	gvk := resource.GroupVersionKind{
		Group:   core.CounterGroup,
		Version: core.CounterVersion,
		Kind:    core.CounterKind,
	}

	if err := shared.DeleteExtension(c.Request.Context(), name, gvk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func convertCounterToHaloFormat(counter core.Counter) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": core.CounterGroup + "/" + core.CounterVersion,
		"kind":       core.CounterKind,
		"metadata": map[string]interface{}{
			"name":              counter.Metadata.Name,
			"creationTimestamp": counter.Metadata.CreationTimestamp,
		},
		"spec": counter.Spec,
	}
}
