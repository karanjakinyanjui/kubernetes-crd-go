package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"github.com/robfig/cron/v3"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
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
	backupConfigFinalizerName = "backup.karanjakinyanjui.github.io/finalizer"
	// Requeue interval for checking schedules
	requeueInterval = 1 * time.Minute
)

// BackupConfigReconciler reconciles a BackupConfig object
type BackupConfigReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}

// +kubebuilder:rbac:groups=backup.karanjakinyanjui.github.io,resources=backupconfigs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=backup.karanjakinyanjui.github.io,resources=backupconfigs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=backup.karanjakinyanjui.github.io,resources=backupconfigs/finalizers,verbs=update
// +kubebuilder:rbac:groups=backup.karanjakinyanjui.github.io,resources=backups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=core,resources=persistentvolumeclaims,verbs=get;list;watch

// Reconcile is the main reconciliation loop
func (r *BackupConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the BackupConfig instance
	backupConfig := &backupv1alpha1.BackupConfig{}
	err := r.Get(ctx, req.NamespacedName, backupConfig)
	if err != nil {
		if errors.IsNotFound(err) {
			log.Info("BackupConfig resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get BackupConfig")
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !backupConfig.ObjectMeta.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, backupConfig)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(backupConfig, backupConfigFinalizerName) {
		controllerutil.AddFinalizer(backupConfig, backupConfigFinalizerName)
		if err := r.Update(ctx, backupConfig); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Skip if paused
	if backupConfig.Spec.Paused {
		log.Info("BackupConfig is paused, skipping reconciliation")
		return ctrl.Result{RequeueAfter: requeueInterval}, nil
	}

	// Validate the schedule
	schedule, err := cron.ParseStandard(backupConfig.Spec.Schedule)
	if err != nil {
		log.Error(err, "Failed to parse schedule")
		r.updateCondition(ctx, backupConfig, metav1.Condition{
			Type:    "Ready",
			Status:  metav1.ConditionFalse,
			Reason:  "InvalidSchedule",
			Message: fmt.Sprintf("Failed to parse schedule: %v", err),
		})
		return ctrl.Result{}, err
	}

	// Calculate next schedule time
	now := time.Now()
	nextSchedule := schedule.Next(now)

	// Update status with next schedule time
	backupConfig.Status.NextScheduleTime = &metav1.Time{Time: nextSchedule}

	// Check if we need to create a new backup
	shouldCreateBackup := false
	if backupConfig.Status.LastScheduleTime == nil {
		// First backup
		shouldCreateBackup = true
	} else {
		// Check if it's time for the next backup
		lastSchedule := backupConfig.Status.LastScheduleTime.Time
		missedSchedules := 0
		for t := schedule.Next(lastSchedule); !t.After(now); t = schedule.Next(t) {
			missedSchedules++
			if missedSchedules > 100 {
				// Too many missed schedules, just schedule the next one
				break
			}
		}
		if missedSchedules > 0 {
			shouldCreateBackup = true
		}
	}

	// Create backup if needed
	if shouldCreateBackup {
		if err := r.createBackup(ctx, backupConfig); err != nil {
			log.Error(err, "Failed to create backup")
			r.updateCondition(ctx, backupConfig, metav1.Condition{
				Type:    "Ready",
				Status:  metav1.ConditionFalse,
				Reason:  "BackupCreationFailed",
				Message: fmt.Sprintf("Failed to create backup: %v", err),
			})
			return ctrl.Result{}, err
		}

		backupConfig.Status.LastScheduleTime = &metav1.Time{Time: now}
		backupConfig.Status.TotalBackups++
	}

	// Update status
	r.updateCondition(ctx, backupConfig, metav1.Condition{
		Type:    "Ready",
		Status:  metav1.ConditionTrue,
		Reason:  "BackupConfigReady",
		Message: "BackupConfig is ready and scheduling backups",
	})

	if err := r.Status().Update(ctx, backupConfig); err != nil {
		log.Error(err, "Failed to update BackupConfig status")
		return ctrl.Result{}, err
	}

	// Clean up old backups based on retention policy
	if err := r.cleanupOldBackups(ctx, backupConfig); err != nil {
		log.Error(err, "Failed to cleanup old backups")
		// Don't fail reconciliation for cleanup errors
	}

	// Requeue to check for next schedule
	requeueAfter := time.Until(nextSchedule)
	if requeueAfter < requeueInterval {
		requeueAfter = requeueInterval
	}

	log.Info("Reconciliation complete", "requeueAfter", requeueAfter)
	return ctrl.Result{RequeueAfter: requeueAfter}, nil
}

func (r *BackupConfigReconciler) createBackup(ctx context.Context, backupConfig *backupv1alpha1.BackupConfig) error {
	log := log.FromContext(ctx)

	backup := &backupv1alpha1.Backup{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-%d", backupConfig.Name, time.Now().Unix()),
			Namespace: backupConfig.Namespace,
			Labels: map[string]string{
				"backup.karanjakinyanjui.github.io/config": backupConfig.Name,
				"backup.karanjakinyanjui.github.io/type":   backupConfig.Spec.Target.Type,
			},
		},
		Spec: backupv1alpha1.BackupSpec{
			BackupConfigRef: backupConfig.Name,
			Target:          backupConfig.Spec.Target,
			Storage:         backupConfig.Spec.Storage,
			Manual:          false,
		},
	}

	// Set TTL if retention policy is defined
	if backupConfig.Spec.RetentionPolicy != nil && backupConfig.Spec.RetentionPolicy.KeepDays != nil {
		ttl := int32(*backupConfig.Spec.RetentionPolicy.KeepDays * 24 * 3600)
		backup.Spec.TTLSecondsAfterFinished = &ttl
	}

	// Set owner reference
	if err := controllerutil.SetControllerReference(backupConfig, backup, r.Scheme); err != nil {
		return err
	}

	log.Info("Creating new backup", "backup", backup.Name)
	return r.Create(ctx, backup)
}

func (r *BackupConfigReconciler) cleanupOldBackups(ctx context.Context, backupConfig *backupv1alpha1.BackupConfig) error {
	log := log.FromContext(ctx)

	if backupConfig.Spec.RetentionPolicy == nil {
		return nil
	}

	// List all backups for this config
	backupList := &backupv1alpha1.BackupList{}
	listOpts := []client.ListOption{
		client.InNamespace(backupConfig.Namespace),
		client.MatchingLabels{
			"backup.karanjakinyanjui.github.io/config": backupConfig.Name,
		},
	}

	if err := r.List(ctx, backupList, listOpts...); err != nil {
		return err
	}

	// Filter successful backups and sort by creation time
	var successfulBackups []backupv1alpha1.Backup
	for _, backup := range backupList.Items {
		if backup.Status.Phase == backupv1alpha1.BackupPhaseSucceeded {
			successfulBackups = append(successfulBackups, backup)
		}
	}

	// Apply retention policy
	retention := backupConfig.Spec.RetentionPolicy
	toDelete := []backupv1alpha1.Backup{}

	// Keep last N backups
	if retention.KeepLast != nil && len(successfulBackups) > int(*retention.KeepLast) {
		// Sort by creation timestamp (oldest first)
		for i := 0; i < len(successfulBackups)-int(*retention.KeepLast); i++ {
			toDelete = append(toDelete, successfulBackups[i])
		}
	}

	// Keep backups for N days
	if retention.KeepDays != nil {
		cutoff := time.Now().AddDate(0, 0, -int(*retention.KeepDays))
		for _, backup := range successfulBackups {
			if backup.CreationTimestamp.Time.Before(cutoff) {
				toDelete = append(toDelete, backup)
			}
		}
	}

	// Delete old backups
	for _, backup := range toDelete {
		log.Info("Deleting old backup", "backup", backup.Name)
		if err := r.Delete(ctx, &backup); err != nil && !errors.IsNotFound(err) {
			return err
		}
	}

	return nil
}

func (r *BackupConfigReconciler) handleDeletion(ctx context.Context, backupConfig *backupv1alpha1.BackupConfig) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	if controllerutil.ContainsFinalizer(backupConfig, backupConfigFinalizerName) {
		log.Info("Cleaning up resources before deletion")

		// Delete all associated backups
		backupList := &backupv1alpha1.BackupList{}
		listOpts := []client.ListOption{
			client.InNamespace(backupConfig.Namespace),
			client.MatchingLabels{
				"backup.karanjakinyanjui.github.io/config": backupConfig.Name,
			},
		}

		if err := r.List(ctx, backupList, listOpts...); err != nil {
			return ctrl.Result{}, err
		}

		for _, backup := range backupList.Items {
			if err := r.Delete(ctx, &backup); err != nil && !errors.IsNotFound(err) {
				return ctrl.Result{}, err
			}
		}

		// Remove finalizer
		controllerutil.RemoveFinalizer(backupConfig, backupConfigFinalizerName)
		if err := r.Update(ctx, backupConfig); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

func (r *BackupConfigReconciler) updateCondition(ctx context.Context, backupConfig *backupv1alpha1.BackupConfig, condition metav1.Condition) {
	condition.LastTransitionTime = metav1.Now()

	// Find and update existing condition or append new one
	found := false
	for i, c := range backupConfig.Status.Conditions {
		if c.Type == condition.Type {
			backupConfig.Status.Conditions[i] = condition
			found = true
			break
		}
	}

	if !found {
		backupConfig.Status.Conditions = append(backupConfig.Status.Conditions, condition)
	}
}

// SetupWithManager sets up the controller with the Manager.
func (r *BackupConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&backupv1alpha1.BackupConfig{}).
		Owns(&backupv1alpha1.Backup{}).
		Complete(r)
}
