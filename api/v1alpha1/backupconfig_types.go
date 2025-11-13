package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BackupConfigSpec defines the desired state of BackupConfig
type BackupConfigSpec struct {
	// Schedule in Cron format for automatic backups
	// +kubebuilder:validation:Required
	Schedule string `json:"schedule"`

	// Target specifies what to backup
	// +kubebuilder:validation:Required
	Target BackupTarget `json:"target"`

	// Storage configuration for backup destination
	// +kubebuilder:validation:Required
	Storage StorageConfig `json:"storage"`

	// RetentionPolicy defines how long backups should be kept
	// +kubebuilder:validation:Optional
	RetentionPolicy *RetentionPolicy `json:"retentionPolicy,omitempty"`

	// Paused when set to true, prevents creation of new backups
	// +kubebuilder:default:=false
	Paused bool `json:"paused,omitempty"`

	// Resources for the backup job
	// +kubebuilder:validation:Optional
	Resources *ResourceRequirements `json:"resources,omitempty"`
}

// BackupTarget defines what should be backed up
type BackupTarget struct {
	// Type of backup: database, volume, or application
	// +kubebuilder:validation:Enum=database;volume;application
	// +kubebuilder:validation:Required
	Type string `json:"type"`

	// Database configuration (when type is database)
	// +kubebuilder:validation:Optional
	Database *DatabaseTarget `json:"database,omitempty"`

	// Volume configuration (when type is volume)
	// +kubebuilder:validation:Optional
	Volume *VolumeTarget `json:"volume,omitempty"`

	// Application configuration (when type is application)
	// +kubebuilder:validation:Optional
	Application *ApplicationTarget `json:"application,omitempty"`
}

// DatabaseTarget defines database backup configuration
type DatabaseTarget struct {
	// Engine: postgres, mysql, mongodb
	// +kubebuilder:validation:Enum=postgres;mysql;mongodb
	// +kubebuilder:validation:Required
	Engine string `json:"engine"`

	// Host address of the database
	// +kubebuilder:validation:Required
	Host string `json:"host"`

	// Port number
	// +kubebuilder:validation:Required
	Port int32 `json:"port"`

	// Database name
	// +kubebuilder:validation:Required
	DatabaseName string `json:"databaseName"`

	// Secret containing credentials (keys: username, password)
	// +kubebuilder:validation:Required
	CredentialsSecret string `json:"credentialsSecret"`

	// Additional parameters for backup command
	// +kubebuilder:validation:Optional
	Parameters map[string]string `json:"parameters,omitempty"`
}

// VolumeTarget defines volume backup configuration
type VolumeTarget struct {
	// PersistentVolumeClaim name
	// +kubebuilder:validation:Required
	ClaimName string `json:"claimName"`

	// Paths to include in backup (if empty, backup entire volume)
	// +kubebuilder:validation:Optional
	IncludePaths []string `json:"includePaths,omitempty"`

	// Paths to exclude from backup
	// +kubebuilder:validation:Optional
	ExcludePaths []string `json:"excludePaths,omitempty"`
}

// ApplicationTarget defines application-specific backup
type ApplicationTarget struct {
	// Namespace containing the application
	// +kubebuilder:validation:Required
	Namespace string `json:"namespace"`

	// Selector to identify application pods
	// +kubebuilder:validation:Required
	Selector map[string]string `json:"selector"`

	// Pre-backup hook command
	// +kubebuilder:validation:Optional
	PreBackupCommand []string `json:"preBackupCommand,omitempty"`

	// Post-backup hook command
	// +kubebuilder:validation:Optional
	PostBackupCommand []string `json:"postBackupCommand,omitempty"`
}

// StorageConfig defines where backups are stored
type StorageConfig struct {
	// Provider: s3, gcs, azure, nfs
	// +kubebuilder:validation:Enum=s3;gcs;azure;nfs
	// +kubebuilder:validation:Required
	Provider string `json:"provider"`

	// Bucket or container name
	// +kubebuilder:validation:Required
	Bucket string `json:"bucket"`

	// Prefix/path within the bucket
	// +kubebuilder:validation:Optional
	Prefix string `json:"prefix,omitempty"`

	// Region (for cloud providers)
	// +kubebuilder:validation:Optional
	Region string `json:"region,omitempty"`

	// Secret containing storage credentials
	// +kubebuilder:validation:Required
	CredentialsSecret string `json:"credentialsSecret"`

	// Endpoint for S3-compatible storage
	// +kubebuilder:validation:Optional
	Endpoint string `json:"endpoint,omitempty"`
}

// RetentionPolicy defines backup retention rules
type RetentionPolicy struct {
	// Keep last N backups
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Optional
	KeepLast *int32 `json:"keepLast,omitempty"`

	// Keep backups for N days
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Optional
	KeepDays *int32 `json:"keepDays,omitempty"`

	// Keep weekly backups
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Optional
	KeepWeekly *int32 `json:"keepWeekly,omitempty"`

	// Keep monthly backups
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Optional
	KeepMonthly *int32 `json:"keepMonthly,omitempty"`
}

// ResourceRequirements defines compute resources for backup jobs
type ResourceRequirements struct {
	// CPU request
	// +kubebuilder:validation:Optional
	CPURequest string `json:"cpuRequest,omitempty"`

	// Memory request
	// +kubebuilder:validation:Optional
	MemoryRequest string `json:"memoryRequest,omitempty"`

	// CPU limit
	// +kubebuilder:validation:Optional
	CPULimit string `json:"cpuLimit,omitempty"`

	// Memory limit
	// +kubebuilder:validation:Optional
	MemoryLimit string `json:"memoryLimit,omitempty"`
}

// BackupConfigStatus defines the observed state of BackupConfig
type BackupConfigStatus struct {
	// Last scheduled backup time
	// +kubebuilder:validation:Optional
	LastScheduleTime *metav1.Time `json:"lastScheduleTime,omitempty"`

	// Next scheduled backup time
	// +kubebuilder:validation:Optional
	NextScheduleTime *metav1.Time `json:"nextScheduleTime,omitempty"`

	// Last successful backup
	// +kubebuilder:validation:Optional
	LastSuccessfulBackup string `json:"lastSuccessfulBackup,omitempty"`

	// Total number of backups created
	// +kubebuilder:default:=0
	TotalBackups int32 `json:"totalBackups"`

	// Number of successful backups
	// +kubebuilder:default:=0
	SuccessfulBackups int32 `json:"successfulBackups"`

	// Number of failed backups
	// +kubebuilder:default:=0
	FailedBackups int32 `json:"failedBackups"`

	// Conditions represent the latest available observations
	// +kubebuilder:validation:Optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bc
// +kubebuilder:printcolumn:name="Schedule",type=string,JSONPath=`.spec.schedule`
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.spec.target.type`
// +kubebuilder:printcolumn:name="Last Backup",type=string,JSONPath=`.status.lastSuccessfulBackup`
// +kubebuilder:printcolumn:name="Total",type=integer,JSONPath=`.status.totalBackups`
// +kubebuilder:printcolumn:name="Success",type=integer,JSONPath=`.status.successfulBackups`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// BackupConfig is the Schema for the backupconfigs API
type BackupConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BackupConfigSpec   `json:"spec,omitempty"`
	Status BackupConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BackupConfigList contains a list of BackupConfig
type BackupConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BackupConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BackupConfig{}, &BackupConfigList{})
}
