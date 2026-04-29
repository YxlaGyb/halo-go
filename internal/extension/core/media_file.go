package core

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	MediaFileGroup    = "storage.halo.run"
	MediaFileVersion  = "v1alpha1"
	MediaFileKind     = "Attachment"
	MediaFilePlural   = "attachments"
	MediaFileSingular = "attachment"
)

type MediaFile struct {
	resource.BaseExtension `json:",inline"`
	Spec   MediaFileSpec   `json:"spec"`
	Status MediaFileStatus `json:"status,omitempty"`
}

func (m *MediaFile) DeepCopy() resource.Extension {
	data, _ := json.Marshal(m)
	copy := &MediaFile{}
	json.Unmarshal(data, copy)
	return copy
}

type MediaFileSpec struct {
	DisplayName    string    `json:"displayName"`
	GroupName      string    `json:"groupName,omitempty"`
	FileName       string    `json:"fileName"`
	FilePath       string    `json:"filePath"`
	FileSize       int64     `json:"fileSize"`
	MimeType       string    `json:"mimeType"`
	MediaType      string    `json:"mediaType"`
	Owner          string    `json:"owner,omitempty"`
	PolicyName     string    `json:"policyName,omitempty"`
	ExternalLink   string    `json:"externalLink,omitempty"`
	UploadedAt     time.Time `json:"uploadedAt"`
}

type MediaFileStatus struct {
	Permalink string `json:"permalink,omitempty"`
}

func NewMediaFile(name string) *MediaFile {
	return &MediaFile{
		BaseExtension: resource.BaseExtension{
			APIVersion: MediaFileGroup + "/" + MediaFileVersion,
			Kind:       MediaFileKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
	}
}

const (
	MediaTypeImage    = "IMAGE"
	MediaTypeVideo    = "VIDEO"
	MediaTypeAudio    = "AUDIO"
	MediaTypeDocument = "DOCUMENT"
	MediaTypeArchive  = "ARCHIVE"
	MediaTypeOther    = "OTHER"
)
