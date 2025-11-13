package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	backupv1alpha1 "github.com/karanjakinyanjui/kubernetes-crd-go/api/v1alpha1"
)

const (
	backupFinalizerName = "backup.karanjakinyanjui.github.io/finalizer"
)

// BackupReconciler reconciles a Backup object
type BackupReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}

// +kubebuilder:rbac:groups=backup.karanjakinyanjui.github.io,resources=backups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=backup.karanjakinyanjui.github.io,resources=backups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=backup.karanjakinyanjui.github.io,resources=backups/finalizers,verbs=update
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups=core,resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=core,resources=persistentvolumeclaims,verbs=get;list;watch

// Reconcile is the main reconciliation loop
func (r *BackupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the Backup instance
	backup := &backupv1alpha1.Backup{}
	err := r.Get(ctx, req.NamespacedName, backup)
	if err != nil {
		if errors.IsNotFound(err) {
			log.Info("Backup resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get Backup")
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !backup.ObjectMeta.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, backup)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(backup, backupFinalizerName) {
		controllerutil.AddFinalizer(backup, backupFinalizerName)
		if err := r.Update(ctx, backup); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Initialize status if needed
	if backup.Status.Phase == "" {
		backup.Status.Phase = backupv1alpha1.BackupPhasePending
		backup.Status.StartTime = &metav1.Time{Time: time.Now()}
		if err := r.Status().Update(ctx, backup); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Handle different phases
	switch backup.Status.Phase {
	case backupv1alpha1.BackupPhasePending:
		return r.handlePendingPhase(ctx, backup)
	case backupv1alpha1.BackupPhaseRunning:
		return r.handleRunningPhase(ctx, backup)
	case backupv1alpha1.BackupPhaseSucceeded, backupv1alpha1.BackupPhaseFailed:
		return r.handleCompletedPhase(ctx, backup)
	}

	return ctrl.Result{}, nil
}

func (r *BackupReconciler) handlePendingPhase(ctx context.Context, backup *backupv1alpha1.Backup) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Check if job already exists
	jobName := fmt.Sprintf("backup-%s", backup.Name)
	job := &batchv1.Job{}
	err := r.Get(ctx, types.NamespacedName{Name: jobName, Namespace: backup.Namespace}, job)

	if err != nil && errors.IsNotFound(err) {
		// Create backup job
		job, err = r.createBackupJob(ctx, backup)
		if err != nil {
			log.Error(err, "Failed to create backup job")
			backup.Status.Phase = backupv1alpha1.BackupPhaseFailed
			backup.Status.Message = fmt.Sprintf("Failed to create job: %v", err)
			backup.Status.Reason = "JobCreationFailed"
			r.Status().Update(ctx, backup)
			return ctrl.Result{}, err
		}

		log.Info("Created backup job", "job", job.Name)
	} else if err != nil {
		return ctrl.Result{}, err
	}

	// Update status to running
	backup.Status.Phase = backupv1alpha1.BackupPhaseRunning
	backup.Status.JobName = job.Name
	backup.Status.Message = "Backup job is running"

	if err := r.Status().Update(ctx, backup); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
}

func (r *BackupReconciler) handleRunningPhase(ctx context.Context, backup *backupv1alpha1.Backup) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Get the job status
	job := &batchv1.Job{}
	err := r.Get(ctx, types.NamespacedName{Name: backup.Status.JobName, Namespace: backup.Namespace}, job)
	if err != nil {
		if errors.IsNotFound(err) {
			backup.Status.Phase = backupv1alpha1.BackupPhaseFailed
			backup.Status.Message = "Backup job not found"
			backup.Status.Reason = "JobNotFound"
			r.Status().Update(ctx, backup)
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Check job status
	if job.Status.Succeeded > 0 {
		backup.Status.Phase = backupv1alpha1.BackupPhaseSucceeded
		backup.Status.CompletionTime = &metav1.Time{Time: time.Now()}
		backup.Status.Message = "Backup completed successfully"
		backup.Status.Reason = "BackupSucceeded"

		// Calculate duration
		if backup.Status.StartTime != nil {
			duration := backup.Status.CompletionTime.Time.Sub(backup.Status.StartTime.Time)
			backup.Status.Duration = duration.String()
		}

		// Update BackupConfig status
		if err := r.updateBackupConfigStatus(ctx, backup, true); err != nil {
			log.Error(err, "Failed to update BackupConfig status")
		}

		log.Info("Backup completed successfully")
	} else if job.Status.Failed > 0 {
		backup.Status.Phase = backupv1alpha1.BackupPhaseFailed
		backup.Status.CompletionTime = &metav1.Time{Time: time.Now()}
		backup.Status.Message = "Backup job failed"
		backup.Status.Reason = "JobFailed"

		// Update BackupConfig status
		if err := r.updateBackupConfigStatus(ctx, backup, false); err != nil {
			log.Error(err, "Failed to update BackupConfig status")
		}

		log.Info("Backup failed")
	} else {
		// Still running
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	if err := r.Status().Update(ctx, backup); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *BackupReconciler) handleCompletedPhase(ctx context.Context, backup *backupv1alpha1.Backup) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Check TTL
	if backup.Spec.TTLSecondsAfterFinished != nil && backup.Status.CompletionTime != nil {
		ttl := time.Duration(*backup.Spec.TTLSecondsAfterFinished) * time.Second
		expiryTime := backup.Status.CompletionTime.Time.Add(ttl)

		if time.Now().After(expiryTime) {
			log.Info("Backup TTL expired, deleting", "backup", backup.Name)
			if err := r.Delete(ctx, backup); err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{}, nil
		}

		// Requeue to check expiry
		requeueAfter := time.Until(expiryTime)
		return ctrl.Result{RequeueAfter: requeueAfter}, nil
	}

	return ctrl.Result{}, nil
}

func (r *BackupReconciler) createBackupJob(ctx context.Context, backup *backupv1alpha1.Backup) (*batchv1.Job, error) {
	log := log.FromContext(ctx)

	// Get BackupConfig for resources configuration
	backupConfig := &backupv1alpha1.BackupConfig{}
	err := r.Get(ctx, types.NamespacedName{
		Name:      backup.Spec.BackupConfigRef,
		Namespace: backup.Namespace,
	}, backupConfig)
	if err != nil {
		return nil, err
	}

	jobName := fmt.Sprintf("backup-%s", backup.Name)

	// Build container based on target type
	container, err := r.buildBackupContainer(backup, backupConfig)
	if err != nil {
		return nil, err
	}

	// Create job
	backoffLimit := int32(3)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName,
			Namespace: backup.Namespace,
			Labels: map[string]string{
				"backup.karanjakinyanjui.github.io/backup": backup.Name,
				"backup.karanjakinyanjui.github.io/config": backup.Spec.BackupConfigRef,
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: &backoffLimit,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"backup.karanjakinyanjui.github.io/backup": backup.Name,
					},
				},
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers:    []corev1.Container{container},
				},
			},
		},
	}

	// Set owner reference
	if err := controllerutil.SetControllerReference(backup, job, r.Scheme); err != nil {
		return nil, err
	}

	log.Info("Creating backup job", "job", jobName)
	if err := r.Create(ctx, job); err != nil {
		return nil, err
	}

	return job, nil
}

func (r *BackupReconciler) buildBackupContainer(backup *backupv1alpha1.Backup, backupConfig *backupv1alpha1.BackupConfig) (corev1.Container, error) {
	target := backup.Spec.Target
	storage := backup.Spec.Storage

	// Base container configuration
	container := corev1.Container{
		Name:            "backup",
		ImagePullPolicy: corev1.PullIfNotPresent,
		Env: []corev1.EnvVar{
			{
				Name:  "BACKUP_NAME",
				Value: backup.Name,
			},
			{
				Name:  "STORAGE_PROVIDER",
				Value: storage.Provider,
			},
			{
				Name:  "STORAGE_BUCKET",
				Value: storage.Bucket,
			},
			{
				Name:  "STORAGE_PREFIX",
				Value: storage.Prefix,
			},
		},
	}

	// Add storage credentials from secret
	container.EnvFrom = []corev1.EnvFromSource{
		{
			SecretRef: &corev1.SecretEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: storage.CredentialsSecret,
				},
			},
		},
	}

	// Configure based on target type
	switch target.Type {
	case "database":
		container.Image = r.getDatabaseBackupImage(target.Database.Engine)
		container.Env = append(container.Env,
			corev1.EnvVar{Name: "DB_ENGINE", Value: target.Database.Engine},
			corev1.EnvVar{Name: "DB_HOST", Value: target.Database.Host},
			corev1.EnvVar{Name: "DB_PORT", Value: fmt.Sprintf("%d", target.Database.Port)},
			corev1.EnvVar{Name: "DB_NAME", Value: target.Database.DatabaseName},
		)
		container.EnvFrom = append(container.EnvFrom, corev1.EnvFromSource{
			SecretRef: &corev1.SecretEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: target.Database.CredentialsSecret,
				},
			},
		})

	case "volume":
		container.Image = "alpine:3.18"
		container.Command = []string{"/bin/sh", "-c"}
		container.Args = []string{
			"tar czf /tmp/backup.tar.gz /data && echo 'Backup created'",
		}
		container.VolumeMounts = []corev1.VolumeMount{
			{
				Name:      "data",
				MountPath: "/data",
				ReadOnly:  true,
			},
		}

	case "application":
		container.Image = "alpine:3.18"
		container.Command = []string{"/bin/sh", "-c"}
		container.Args = []string{
			"echo 'Application backup placeholder'",
		}
	}

	// Apply resource requirements
	if backupConfig.Spec.Resources != nil {
		res := backupConfig.Spec.Resources
		container.Resources = corev1.ResourceRequirements{
			Requests: corev1.ResourceList{},
			Limits:   corev1.ResourceList{},
		}

		if res.CPURequest != "" {
			container.Resources.Requests[corev1.ResourceCPU] = resource.MustParse(res.CPURequest)
		}
		if res.MemoryRequest != "" {
			container.Resources.Requests[corev1.ResourceMemory] = resource.MustParse(res.MemoryRequest)
		}
		if res.CPULimit != "" {
			container.Resources.Limits[corev1.ResourceCPU] = resource.MustParse(res.CPULimit)
		}
		if res.MemoryLimit != "" {
			container.Resources.Limits[corev1.ResourceMemory] = resource.MustParse(res.MemoryLimit)
		}
	}

	return container, nil
}

func (r *BackupReconciler) getDatabaseBackupImage(engine string) string {
	images := map[string]string{
		"postgres": "postgres:15-alpine",
		"mysql":    "mysql:8-oracle",
		"mongodb":  "mongo:7",
	}

	if image, ok := images[engine]; ok {
		return image
	}

	return "alpine:3.18"
}

func (r *BackupReconciler) updateBackupConfigStatus(ctx context.Context, backup *backupv1alpha1.Backup, success bool) error {
	backupConfig := &backupv1alpha1.BackupConfig{}
	err := r.Get(ctx, types.NamespacedName{
		Name:      backup.Spec.BackupConfigRef,
		Namespace: backup.Namespace,
	}, backupConfig)
	if err != nil {
		return err
	}

	if success {
		backupConfig.Status.SuccessfulBackups++
		backupConfig.Status.LastSuccessfulBackup = backup.Name
	} else {
		backupConfig.Status.FailedBackups++
	}

	return r.Status().Update(ctx, backupConfig)
}

func (r *BackupReconciler) handleDeletion(ctx context.Context, backup *backupv1alpha1.Backup) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	if controllerutil.ContainsFinalizer(backup, backupFinalizerName) {
		log.Info("Cleaning up backup resources")

		// Delete associated job if it exists
		if backup.Status.JobName != "" {
			job := &batchv1.Job{}
			err := r.Get(ctx, types.NamespacedName{
				Name:      backup.Status.JobName,
				Namespace: backup.Namespace,
			}, job)
			if err == nil {
				propagation := metav1.DeletePropagationBackground
				if err := r.Delete(ctx, job, &client.DeleteOptions{
					PropagationPolicy: &propagation,
				}); err != nil && !errors.IsNotFound(err) {
					return ctrl.Result{}, err
				}
			}
		}

		// Remove finalizer
		controllerutil.RemoveFinalizer(backup, backupFinalizerName)
		if err := r.Update(ctx, backup); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *BackupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&backupv1alpha1.Backup{}).
		Owns(&batchv1.Job{}).
		Complete(r)
}
