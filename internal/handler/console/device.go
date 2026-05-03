package console

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Device struct {
	APIVersion string         `json:"apiVersion"`
	Kind       string         `json:"kind"`
	Metadata   *DeviceMetadata `json:"metadata"`
	Spec       *DeviceSpec     `json:"spec"`
}

type DeviceMetadata struct {
	Name              string    `json:"name"`
	CreationTimestamp time.Time `json:"creationTimestamp"`
}

type DeviceSpec struct {
	PrincipalName    string     `json:"principalName"`
	DeviceId         string     `json:"deviceId"`
	SessionId        string     `json:"sessionId"`
	LastAccessedTime *time.Time `json:"lastAccessedTime,omitempty"`
	UserAgent        string     `json:"userAgent,omitempty"`
	IpAddress        string     `json:"ipAddress,omitempty"`
}

type DeviceDto struct {
	Device        *Device `json:"device"`
	CurrentDevice bool    `json:"currentDevice"`
	Active        bool    `json:"active"`
}

func ListDevices(c *gin.Context) {
	c.JSON(http.StatusOK, []interface{}{})
}

func RevokeDevice(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
