package v1alpha1

import (
	"fmt"

	"github.com/robfig/cron/v3"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var backupconfiglog = logf.Log.WithName("backupconfig-resource")

func (r *BackupConfig) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

// +kubebuilder:webhook:path=/mutate-backup-karanjakinyanjui-github-io-v1alpha1-backupconfig,mutating=true,failurePolicy=fail,sideEffects=None,groups=backup.karanjakinyanjui.github.io,resources=backupconfigs,verbs=create;update,versions=v1alpha1,name=mbackupconfig.kb.io,admissionReviewVersions=v1

var _ webhook.Defaulter = &BackupConfig{}

// Default implements webhook.Defaulter
func (r *BackupConfig) Default() {
	backupconfiglog.Info("default", "name", r.Name)

	// Set default retention policy if not specified
	if r.Spec.RetentionPolicy == nil {
		keepLast := int32(7)
		r.Spec.RetentionPolicy = &RetentionPolicy{
			KeepLast: &keepLast,
		}
	}

	// Set default resources if not specified
	if r.Spec.Resources == nil {
		r.Spec.Resources = &ResourceRequirements{
			CPURequest:    "100m",
			MemoryRequest: "128Mi",
			CPULimit:      "500m",
			MemoryLimit:   "512Mi",
		}
	}
}

// +kubebuilder:webhook:path=/validate-backup-karanjakinyanjui-github-io-v1alpha1-backupconfig,mutating=false,failurePolicy=fail,sideEffects=None,groups=backup.karanjakinyanjui.github.io,resources=backupconfigs,verbs=create;update,versions=v1alpha1,name=vbackupconfig.kb.io,admissionReviewVersions=v1

var _ webhook.Validator = &BackupConfig{}

// ValidateCreate implements webhook.Validator
func (r *BackupConfig) ValidateCreate() (admission.Warnings, error) {
	backupconfiglog.Info("validate create", "name", r.Name)
	return nil, r.validateBackupConfig()
}

// ValidateUpdate implements webhook.Validator
func (r *BackupConfig) ValidateUpdate(old runtime.Object) (admission.Warnings, error) {
	backupconfiglog.Info("validate update", "name", r.Name)
	return nil, r.validateBackupConfig()
}

// ValidateDelete implements webhook.Validator
func (r *BackupConfig) ValidateDelete() (admission.Warnings, error) {
	backupconfiglog.Info("validate delete", "name", r.Name)
	return nil, nil
}

func (r *BackupConfig) validateBackupConfig() error {
	// Validate schedule format
	if _, err := cron.ParseStandard(r.Spec.Schedule); err != nil {
		return fmt.Errorf("invalid schedule format: %v", err)
	}

	// Validate target configuration
	if err := r.validateTarget(); err != nil {
		return err
	}

	// Validate storage configuration
	if err := r.validateStorage(); err != nil {
		return err
	}

	return nil
}

func (r *BackupConfig) validateTarget() error {
	target := r.Spec.Target

	switch target.Type {
	case "database":
		if target.Database == nil {
			return fmt.Errorf("database configuration is required when type is 'database'")
		}
		if target.Database.Host == "" {
			return fmt.Errorf("database host is required")
		}
		if target.Database.Port <= 0 {
			return fmt.Errorf("database port must be positive")
		}
		if target.Database.CredentialsSecret == "" {
			return fmt.Errorf("database credentials secret is required")
		}
	case "volume":
		if target.Volume == nil {
			return fmt.Errorf("volume configuration is required when type is 'volume'")
		}
		if target.Volume.ClaimName == "" {
			return fmt.Errorf("volume claim name is required")
		}
	case "application":
		if target.Application == nil {
			return fmt.Errorf("application configuration is required when type is 'application'")
		}
		if target.Application.Namespace == "" {
			return fmt.Errorf("application namespace is required")
		}
		if len(target.Application.Selector) == 0 {
			return fmt.Errorf("application selector is required")
		}
	default:
		return fmt.Errorf("invalid target type: %s", target.Type)
	}

	return nil
}

func (r *BackupConfig) validateStorage() error {
	storage := r.Spec.Storage

	if storage.Bucket == "" {
		return fmt.Errorf("storage bucket is required")
	}

	if storage.CredentialsSecret == "" {
		return fmt.Errorf("storage credentials secret is required")
	}

	switch storage.Provider {
	case "s3", "gcs", "azure", "nfs":
		// Valid providers
	default:
		return fmt.Errorf("invalid storage provider: %s", storage.Provider)
	}

	return nil
}
