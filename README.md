# Kubernetes Backup Operator

A production-ready Kubernetes operator for managing database and application backups, built with Go and the Operator SDK. This project demonstrates real-world Kubernetes operator patterns and Custom Resource Definitions (CRDs).

## 📚 Learning Project

This project is designed to help experienced Python and TypeScript developers learn Go in the context of Kubernetes and operators. See [LEARNING_PLAN.md](./LEARNING_PLAN.md) for a comprehensive guide.

## 🎯 Features

### Custom Resources

- **BackupConfig**: Declarative backup configuration with scheduling
- **Backup**: Individual backup instances with lifecycle management

### Capabilities

- ✅ **Automated Scheduling**: Cron-based backup scheduling
- ✅ **Multiple Backup Types**: Database, Volume, and Application backups
- ✅ **Storage Providers**: S3, GCS, Azure Blob, NFS support
- ✅ **Retention Policies**: Flexible retention rules (keep last N, days, weekly, monthly)
- ✅ **Resource Management**: Configurable CPU and memory limits
- ✅ **Webhooks**: Admission webhooks for validation and defaults
- ✅ **Metrics**: Prometheus metrics for monitoring
- ✅ **Finalizers**: Proper cleanup on resource deletion
- ✅ **Status Tracking**: Comprehensive status reporting

## 🏗️ Architecture

```
┌─────────────────┐
│  BackupConfig   │  (User creates)
│  - Schedule     │
│  - Target       │
│  - Storage      │
└────────┬────────┘
         │
         │ (Controller watches)
         ▼
┌─────────────────┐
│   Controller    │
│  - Reconcile    │
│  - Schedule     │
│  - Retention    │
└────────┬────────┘
         │
         │ (Creates)
         ▼
┌─────────────────┐
│     Backup      │  (Backup instance)
│  - Status       │
│  - Job          │
└────────┬────────┘
         │
         │ (Manages)
         ▼
┌─────────────────┐
│  Kubernetes Job │  (Performs backup)
└─────────────────┘
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Kubernetes cluster (local or remote)
- kubectl configured
- Docker (for building images)

### Installation

1. **Clone the repository**:
```bash
git clone https://github.com/karanjakinyanjui/kubernetes-crd-go.git
cd kubernetes-crd-go
```

2. **Install dependencies**:
```bash
go mod download
```

3. **Install CRDs**:
```bash
make install
```

4. **Run the operator locally**:
```bash
make run
```

Or deploy to cluster:
```bash
make docker-build IMG=your-registry/backup-operator:latest
make docker-push IMG=your-registry/backup-operator:latest
make deploy IMG=your-registry/backup-operator:latest
```

### Usage

1. **Create secrets for credentials**:
```bash
kubectl apply -f config/samples/secrets.yaml
```

2. **Create a BackupConfig**:
```bash
kubectl apply -f config/samples/backup_v1alpha1_backupconfig.yaml
```

3. **Check status**:
```bash
kubectl get backupconfigs
kubectl get backups
```

## 📖 Examples

### PostgreSQL Database Backup

```yaml
apiVersion: backup.karanjakinyanjui.github.io/v1alpha1
kind: BackupConfig
metadata:
  name: postgres-backup
spec:
  schedule: "0 2 * * *"  # Daily at 2 AM
  target:
    type: database
    database:
      engine: postgres
      host: postgres.default.svc.cluster.local
      port: 5432
      databaseName: mydb
      credentialsSecret: postgres-creds
  storage:
    provider: s3
    bucket: my-backups
    region: us-east-1
    credentialsSecret: aws-creds
  retentionPolicy:
    keepLast: 7
```

### Volume Backup

```yaml
apiVersion: backup.karanjakinyanjui.github.io/v1alpha1
kind: BackupConfig
metadata:
  name: volume-backup
spec:
  schedule: "0 */6 * * *"  # Every 6 hours
  target:
    type: volume
    volume:
      claimName: app-data-pvc
      includePaths:
        - /data/important
  storage:
    provider: gcs
    bucket: my-gcs-bucket
    credentialsSecret: gcs-creds
  retentionPolicy:
    keepLast: 14
```

## 🧪 Development

### Running Tests

```bash
make test
```

### Code Generation

Generate CRD manifests and deepcopy code:
```bash
make manifests generate
```

### Linting

```bash
make lint
```

### Building

Build the binary:
```bash
make build
```

Build Docker image:
```bash
make docker-build IMG=backup-operator:latest
```

## 📊 Monitoring

The operator exposes Prometheus metrics on `:8080/metrics`:

- `backup_operator_backups_total`: Total backups created
- `backup_operator_backups_success_total`: Successful backups
- `backup_operator_backups_failed_total`: Failed backups
- `backup_operator_backup_duration_seconds`: Backup duration
- `backup_operator_backup_size_bytes`: Backup size
- `backup_operator_backupconfig_status`: BackupConfig status

## 🔍 Key Go Concepts Demonstrated

1. **Interfaces**: Extensive use of Go interfaces (client.Client, runtime.Object)
2. **Goroutines**: Concurrent reconciliation loops
3. **Channels**: Event handling in controllers
4. **Error Handling**: Idiomatic Go error handling patterns
5. **Structs and Methods**: Object-oriented patterns in Go
6. **Packages**: Proper code organization
7. **Testing**: Table-driven tests, mocking, benchmarks
8. **Context**: Context propagation for cancellation
9. **Pointers**: Efficient memory management
10. **Generics**: Type-safe operations (via controller-runtime)

## 📚 Learning Resources

See [LEARNING_PLAN.md](./LEARNING_PLAN.md) for:
- Step-by-step learning guide
- Go concepts explained for Python/TypeScript developers
- Kubernetes operator patterns
- Best practices and production considerations

## 🤝 Contributing

This is a learning project! Feel free to:
- Add new backup types
- Implement additional storage providers
- Improve error handling
- Add more comprehensive tests
- Enhance documentation

## 📝 License

Apache License 2.0 - See LICENSE file for details

## 🙏 Acknowledgments

Built with:
- [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime)
- [kubebuilder](https://github.com/kubernetes-sigs/kubebuilder)
- [operator-sdk](https://github.com/operator-framework/operator-sdk)
