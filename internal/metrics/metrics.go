package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

var (
	// BackupTotal tracks the total number of backups created
	BackupTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "backup_operator_backups_total",
			Help: "Total number of backups created",
		},
		[]string{"namespace", "config", "type"},
	)

	// BackupSuccess tracks successful backups
	BackupSuccess = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "backup_operator_backups_success_total",
			Help: "Total number of successful backups",
		},
		[]string{"namespace", "config", "type"},
	)

	// BackupFailures tracks failed backups
	BackupFailures = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "backup_operator_backups_failed_total",
			Help: "Total number of failed backups",
		},
		[]string{"namespace", "config", "type"},
	)

	// BackupDuration tracks backup duration in seconds
	BackupDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "backup_operator_backup_duration_seconds",
			Help:    "Duration of backup operations in seconds",
			Buckets: prometheus.ExponentialBuckets(10, 2, 10), // 10s to ~2.8 hours
		},
		[]string{"namespace", "config", "type"},
	)

	// BackupSize tracks backup size in bytes
	BackupSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "backup_operator_backup_size_bytes",
			Help:    "Size of backups in bytes",
			Buckets: prometheus.ExponentialBuckets(1024*1024, 2, 15), // 1MB to ~16GB
		},
		[]string{"namespace", "config", "type"},
	)

	// BackupConfigStatus tracks the status of backup configurations
	BackupConfigStatus = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "backup_operator_backupconfig_status",
			Help: "Status of backup configurations (1 = ready, 0 = not ready)",
		},
		[]string{"namespace", "name"},
	)

	// ReconciliationDuration tracks controller reconciliation duration
	ReconciliationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "backup_operator_reconciliation_duration_seconds",
			Help:    "Duration of reconciliation loops in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"controller"},
	)
)

func init() {
	// Register custom metrics with the global prometheus registry
	metrics.Registry.MustRegister(
		BackupTotal,
		BackupSuccess,
		BackupFailures,
		BackupDuration,
		BackupSize,
		BackupConfigStatus,
		ReconciliationDuration,
	)
}

// RecordBackupCreated records that a backup was created
func RecordBackupCreated(namespace, config, backupType string) {
	BackupTotal.WithLabelValues(namespace, config, backupType).Inc()
}

// RecordBackupSuccess records a successful backup
func RecordBackupSuccess(namespace, config, backupType string, duration float64, size int64) {
	BackupSuccess.WithLabelValues(namespace, config, backupType).Inc()
	BackupDuration.WithLabelValues(namespace, config, backupType).Observe(duration)
	BackupSize.WithLabelValues(namespace, config, backupType).Observe(float64(size))
}

// RecordBackupFailure records a failed backup
func RecordBackupFailure(namespace, config, backupType string) {
	BackupFailures.WithLabelValues(namespace, config, backupType).Inc()
}

// SetBackupConfigStatus sets the status of a backup configuration
func SetBackupConfigStatus(namespace, name string, ready bool) {
	value := 0.0
	if ready {
		value = 1.0
	}
	BackupConfigStatus.WithLabelValues(namespace, name).Set(value)
}

// RecordReconciliation records the duration of a reconciliation loop
func RecordReconciliation(controller string, duration float64) {
	ReconciliationDuration.WithLabelValues(controller).Observe(duration)
}
