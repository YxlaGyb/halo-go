package migration

import (
	"encoding/json"
	"time"

	"openolah/internal/extension/resource"
)

const (
	BackupGroup    = "migration.halo.run"
	BackupVersion  = "v1alpha1"
	BackupKind     = "Backup"
	BackupPlural   = "backups"
	BackupSingular = "backup"
)

type Backup struct {
	resource.BaseExtension `json:",inline"`
	Spec                   BackupSpec   `json:"spec"`
	Status                 BackupStatus `json:"status,omitempty"`
}

func (b *Backup) DeepCopy() resource.Extension {
	data, _ := json.Marshal(b)
	copy := &Backup{}
	json.Unmarshal(data, copy)
	return copy
}

type BackupSpec struct {
	Format    string     `json:"format,omitempty"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

type BackupStatus struct {
	Phase               BackupPhase `json:"phase,omitempty"`
	StartTimestamp      *time.Time  `json:"startTimestamp,omitempty"`
	CompletionTimestamp *time.Time  `json:"completionTimestamp,omitempty"`
	Filename            string      `json:"filename,omitempty"`
	Size                int64       `json:"size,omitempty"`
	FailureReason       string      `json:"failureReason,omitempty"`
	FailureMessage      string      `json:"failureMessage,omitempty"`
}

type BackupPhase string

const (
	BackupPhasePending   BackupPhase = "PENDING"
	BackupPhaseRunning   BackupPhase = "RUNNING"
	BackupPhaseSucceeded BackupPhase = "SUCCEEDED"
	BackupPhaseFailed    BackupPhase = "FAILED"
)

func NewBackup(name string) *Backup {
	return &Backup{
		BaseExtension: resource.BaseExtension{
			APIVersion: BackupGroup + "/" + BackupVersion,
			Kind:       BackupKind,
			Metadata: &resource.ObjectMeta{
				Name:   name,
				Labels: make(map[string]string),
			},
		},
		Spec:   BackupSpec{},
		Status: BackupStatus{Phase: BackupPhasePending},
	}
}

func (b *Backup) GetStatusOrDefault() *BackupStatus {
	return &b.Status
}

func (b *Backup) IsTerminal() bool {
	return b.Status.Phase == BackupPhaseSucceeded || b.Status.Phase == BackupPhaseFailed
}
