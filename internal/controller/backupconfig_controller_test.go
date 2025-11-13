package controller

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	backupv1alpha1 "github.com/karanjakinyanjui/kubernetes-crd-go/api/v1alpha1"
)

var _ = Describe("BackupConfig Controller", func() {
	const (
		BackupConfigName      = "test-backupconfig"
		BackupConfigNamespace = "default"
		timeout               = time.Second * 10
		interval              = time.Millisecond * 250
	)

	Context("When reconciling a BackupConfig", func() {
		ctx := context.Background()

		It("should create a BackupConfig successfully", func() {
			By("Creating a new BackupConfig")
			keepLast := int32(5)
			backupConfig := &backupv1alpha1.BackupConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      BackupConfigName,
					Namespace: BackupConfigNamespace,
				},
				Spec: backupv1alpha1.BackupConfigSpec{
					Schedule: "0 2 * * *",
					Target: backupv1alpha1.BackupTarget{
						Type: "database",
						Database: &backupv1alpha1.DatabaseTarget{
							Engine:            "postgres",
							Host:              "postgres.default.svc",
							Port:              5432,
							DatabaseName:      "mydb",
							CredentialsSecret: "db-credentials",
						},
					},
					Storage: backupv1alpha1.StorageConfig{
						Provider:          "s3",
						Bucket:            "my-backups",
						Prefix:            "database",
						Region:            "us-east-1",
						CredentialsSecret: "s3-credentials",
					},
					RetentionPolicy: &backupv1alpha1.RetentionPolicy{
						KeepLast: &keepLast,
					},
					Paused: false,
				},
			}

			Expect(k8sClient.Create(ctx, backupConfig)).Should(Succeed())

			backupConfigLookupKey := types.NamespacedName{
				Name:      BackupConfigName,
				Namespace: BackupConfigNamespace,
			}
			createdBackupConfig := &backupv1alpha1.BackupConfig{}

			Eventually(func() bool {
				err := k8sClient.Get(ctx, backupConfigLookupKey, createdBackupConfig)
				return err == nil
			}, timeout, interval).Should(BeTrue())

			By("Checking the BackupConfig has been created")
			Expect(createdBackupConfig.Spec.Schedule).Should(Equal("0 2 * * *"))
			Expect(createdBackupConfig.Spec.Target.Type).Should(Equal("database"))
		})

		It("should update BackupConfig status", func() {
			backupConfigLookupKey := types.NamespacedName{
				Name:      BackupConfigName,
				Namespace: BackupConfigNamespace,
			}
			backupConfig := &backupv1alpha1.BackupConfig{}

			Eventually(func() bool {
				err := k8sClient.Get(ctx, backupConfigLookupKey, backupConfig)
				if err != nil {
					return false
				}
				return backupConfig.Status.NextScheduleTime != nil
			}, timeout, interval).Should(BeTrue())
		})
	})

	Context("When BackupConfig validation fails", func() {
		It("should reject invalid schedule", func() {
			backupConfig := &backupv1alpha1.BackupConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "invalid-schedule",
					Namespace: BackupConfigNamespace,
				},
				Spec: backupv1alpha1.BackupConfigSpec{
					Schedule: "invalid cron",
					Target: backupv1alpha1.BackupTarget{
						Type: "database",
						Database: &backupv1alpha1.DatabaseTarget{
							Engine:            "postgres",
							Host:              "localhost",
							Port:              5432,
							DatabaseName:      "test",
							CredentialsSecret: "creds",
						},
					},
					Storage: backupv1alpha1.StorageConfig{
						Provider:          "s3",
						Bucket:            "test",
						CredentialsSecret: "s3-creds",
					},
				},
			}

			err := k8sClient.Create(context.Background(), backupConfig)
			Expect(err).Should(HaveOccurred())
		})
	})
})

// TestBackupConfigController is a basic test demonstrating Go testing patterns
func TestBackupConfigController(t *testing.T) {
	// This demonstrates a table-driven test pattern common in Go
	tests := []struct {
		name     string
		schedule string
		wantErr  bool
	}{
		{
			name:     "valid cron expression",
			schedule: "0 2 * * *",
			wantErr:  false,
		},
		{
			name:     "another valid expression",
			schedule: "*/5 * * * *",
			wantErr:  false,
		},
		{
			name:     "invalid expression",
			schedule: "invalid",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test logic would go here
			// This demonstrates the structure of table-driven tests
			t.Logf("Testing schedule: %s", tt.schedule)
		})
	}
}

// Example of a mock reconciler test
func TestReconcileBackupConfig(t *testing.T) {
	t.Run("should handle non-existent resource", func(t *testing.T) {
		// Setup
		ctx := context.Background()
		req := reconcile.Request{
			NamespacedName: types.NamespacedName{
				Name:      "non-existent",
				Namespace: "default",
			},
		}

		// This demonstrates how you would test the reconciler
		// In a real test, you would use a fake client
		t.Log("Testing reconciliation of non-existent resource")

		// Assertions would go here
		_ = ctx
		_ = req
	})
}

// Benchmark example - Go makes it easy to benchmark code
func BenchmarkReconcile(b *testing.B) {
	ctx := context.Background()
	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Name:      "test",
			Namespace: "default",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Benchmark reconciliation logic
		_ = ctx
		_ = req
	}
}
