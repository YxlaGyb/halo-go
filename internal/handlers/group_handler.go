package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Group struct {
	APIVersion string      `json:"apiVersion"`
	Kind       string      `json:"kind"`
	Metadata   GroupMeta   `json:"metadata"`
	Spec       GroupSpec   `json:"spec"`
	Status     GroupStatus `json:"status"`
}

type GroupMeta struct {
	Name              string `json:"name"`
	UID               string `json:"uid,omitempty"`
	CreationTimestamp string `json:"creationTimestamp,omitempty"`
}

type GroupSpec struct {
	DisplayName string `json:"displayName"`
}

type GroupStatus struct {
	TotalAttachments int `json:"totalAttachments"`
}

var groups = []Group{
	{
		APIVersion: "storage.halo.run/v1alpha1",
		Kind:       "Group",
		Metadata: GroupMeta{
			Name:              "default",
			UID:               "1",
			CreationTimestamp: time.Now().Format(time.RFC3339),
		},
		Spec: GroupSpec{
			DisplayName: "默认分组",
		},
		Status: GroupStatus{
			TotalAttachments: 0,
		},
	},
}

func ListGroups(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"apiVersion":  "storage.halo.run/v1alpha1",
		"kind":        "GroupList",
		"items":       groups,
		"first":       true,
		"last":        true,
		"hasNext":     false,
		"hasPrevious": false,
		"total":       len(groups),
		"totalPages":  1,
		"page":        1,
		"size":        len(groups),
	})
}

func GetGroup(c *gin.Context) {
	name := c.Param("name")

	for _, g := range groups {
		if g.Metadata.Name == name {
			c.JSON(http.StatusOK, g)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
}

func CreateGroup(c *gin.Context) {
	var req Group
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.APIVersion = "storage.halo.run/v1alpha1"
	req.Kind = "Group"
	req.Metadata.UID = string(len(groups) + 1)
	req.Metadata.CreationTimestamp = time.Now().Format(time.RFC3339)
	req.Status = GroupStatus{TotalAttachments: 0}

	groups = append(groups, req)

	c.JSON(http.StatusOK, req)
}

func UpdateGroup(c *gin.Context) {
	name := c.Param("name")

	var req Group
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, g := range groups {
		if g.Metadata.Name == name {
			req.APIVersion = "storage.halo.run/v1alpha1"
			req.Kind = "Group"
			req.Metadata.Name = name
			groups[i] = req
			c.JSON(http.StatusOK, req)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
}

func DeleteGroup(c *gin.Context) {
	name := c.Param("name")

	for i, g := range groups {
		if g.Metadata.Name == name {
			groups = append(groups[:i], groups[i+1:]...)
			c.Status(http.StatusNoContent)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
}
