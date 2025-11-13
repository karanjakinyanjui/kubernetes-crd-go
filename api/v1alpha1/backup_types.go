package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BackupPhase represents the current phase of a backup
// +kubebuilder:validation:Enum=Pending;Running;Succeeded;Failed;Deleting
type BackupPhase string

const (
	BackupPhasePending   BackupPhase = "Pending"
	BackupPhaseRunning   BackupPhase = "Running"
	BackupPhaseSucceeded BackupPhase = "Succeeded"
	BackupPhaseFailed    BackupPhase = "Failed"
	BackupPhaseDeleting  BackupPhase = "Deleting"
)

// BackupSpec defines the desired state of Backup
type BackupSpec struct {
	// BackupConfigRef references the BackupConfig that created this backup
	// +kubebuilder:validation:Required
	BackupConfigRef string `json:"backupConfigRef"`

	// Target specifies what to backup (inherited from BackupConfig)
	// +kubebuilder:validation:Required
	Target BackupTarget `json:"target"`

	// Storage configuration (inherited from BackupConfig)
	// +kubebuilder:validation:Required
	Storage StorageConfig `json:"storage"`

	// TTL (time to live) for this backup in seconds
	// +kubebuilder:validation:Optional
	TTLSecondsAfterFinished *int32 `json:"ttlSecondsAfterFinished,omitempty"`

	// Manual indicates if this is a manually triggered backup
	// +kubebuilder:default:=false
	Manual bool `json:"manual,omitempty"`
}

// BackupStatus defines the observed state of Backup
type BackupStatus struct {
	// Phase represents the current phase of the backup
	// +kubebuilder:validation:Optional
	Phase BackupPhase `json:"phase,omitempty"`

	// StartTime is the time when backup started
	// +kubebuilder:validation:Optional
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// CompletionTime is the time when backup completed
	// +kubebuilder:validation:Optional
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`

	// Duration of the backup operation
	// +kubebuilder:validation:Optional
	Duration string `json:"duration,omitempty"`

	// BackupSize is the size of the backup in bytes
	// +kubebuilder:validation:Optional
	BackupSize string `json:"backupSize,omitempty"`

	// StoragePath where the backup is stored
	// +kubebuilder:validation:Optional
	StoragePath string `json:"storagePath,omitempty"`

	// JobName is the name of the Kubernetes Job performing the backup
	// +kubebuilder:validation:Optional
	JobName string `json:"jobName,omitempty"`

	// Message provides additional information about the backup status
	// +kubebuilder:validation:Optional
	Message string `json:"message,omitempty"`

	// Reason for the current status
	// +kubebuilder:validation:Optional
	Reason string `json:"reason,omitempty"`

	// Conditions represent the latest available observations
	// +kubebuilder:validation:Optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// Metrics from the backup operation
	// +kubebuilder:validation:Optional
	Metrics *BackupMetrics `json:"metrics,omitempty"`
}

// BackupMetrics contains metrics about the backup operation
type BackupMetrics struct {
	// FilesProcessed is the number of files processed
	// +kubebuilder:validation:Optional
	FilesProcessed int64 `json:"filesProcessed,omitempty"`

	// BytesProcessed is the number of bytes processed
	// +kubebuilder:validation:Optional
	BytesProcessed int64 `json:"bytesProcessed,omitempty"`

	// CompressionRatio achieved during backup
	// +kubebuilder:validation:Optional
	CompressionRatio float64 `json:"compressionRatio,omitempty"`

	// TransferRate in bytes per second
	// +kubebuilder:validation:Optional
	TransferRate float64 `json:"transferRate,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bk
// +kubebuilder:printcolumn:name="Config",type=string,JSONPath=`.spec.backupConfigRef`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Size",type=string,JSONPath=`.status.backupSize`
// +kubebuilder:printcolumn:name="Duration",type=string,JSONPath=`.status.duration`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Backup is the Schema for the backups API
type Backup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BackupSpec   `json:"spec,omitempty"`
	Status BackupStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BackupList contains a list of Backup
type BackupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Backup `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Backup{}, &BackupList{})
}
