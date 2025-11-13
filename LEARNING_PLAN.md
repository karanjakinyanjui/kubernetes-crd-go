# Go + Kubernetes CRD Learning Plan

A comprehensive guide for Python/TypeScript developers learning Go through building Kubernetes operators.

## 🎯 Overview

This learning plan is structured to help you understand:
1. Go language fundamentals (comparing with Python/TS)
2. Kubernetes concepts and CRDs
3. Operator patterns and best practices
4. Production-ready Go applications

**Estimated Time**: 2-3 weeks (10-15 hours/week)

---

## Phase 1: Go Fundamentals (Week 1)

### Day 1-2: Go Basics & Syntax

#### Core Concepts

**1. Package System**
```go
// Go uses explicit package declarations
package main  // Entry point

// Import packages
import (
    "fmt"           // Standard library
    "github.com/..." // External packages
)
```

**Python/TS Comparison:**
- Python: `import module` or `from module import func`
- TypeScript: `import { func } from 'module'`
- Go: All imports at the top, explicit package names

**2. Variables and Types**
```go
// Static typing (like TypeScript)
var name string = "backup"
age := 25  // Type inference (like TS const age = 25)

// Go is strictly typed - no implicit conversions
var x int = 10
var y float64 = float64(x)  // Explicit conversion needed
```

**Key Differences:**
- Go has no `var`, `let`, `const` distinction like TS
- `:=` for short variable declaration (inside functions only)
- No implicit type coercion (unlike Python)

**3. Structs (Classes Alternative)**
```go
// Structs are like Python classes or TS interfaces
type BackupConfig struct {
    Name     string
    Schedule string
    Enabled  bool
}

// Creating instances
config := BackupConfig{
    Name:     "postgres-backup",
    Schedule: "0 2 * * *",
    Enabled:  true,
}
```

**Python Equivalent:**
```python
class BackupConfig:
    def __init__(self, name, schedule, enabled):
        self.name = name
        self.schedule = schedule
        self.enabled = enabled
```

**TypeScript Equivalent:**
```typescript
interface BackupConfig {
    name: string;
    schedule: string;
    enabled: boolean;
}
```

**4. Methods on Structs**
```go
// Methods are functions with receivers
func (b *BackupConfig) IsValid() bool {
    return b.Schedule != ""
}

// Usage
if config.IsValid() {
    fmt.Println("Config is valid")
}
```

**Python Equivalent:**
```python
class BackupConfig:
    def is_valid(self):
        return self.schedule != ""
```

**5. Pointers (Important!)**
```go
// & gets address, * dereferences
value := 42
ptr := &value    // ptr is a pointer to value
*ptr = 100       // Changes value to 100

// Why pointers matter:
func (b *BackupConfig) Enable() {
    b.Enabled = true  // Modifies the original
}

func (b BackupConfig) TryEnable() {
    b.Enabled = true  // Only modifies a copy!
}
```

**Key Insight**: Use pointer receivers (`*Type`) when you want to modify the struct or avoid copying large structs.

#### 🎯 Exercise 1: Basic Go Program

Create `exercises/day1/main.go`:

```go
package main

import "fmt"

type Backup struct {
    Name      string
    Size      int64
    Completed bool
}

func (b *Backup) Complete(size int64) {
    b.Completed = true
    b.Size = size
}

func (b Backup) String() string {
    status := "pending"
    if b.Completed {
        status = "completed"
    }
    return fmt.Sprintf("Backup %s: %s (%d bytes)",
        b.Name, status, b.Size)
}

func main() {
    backup := &Backup{Name: "db-backup-001"}
    fmt.Println(backup)

    backup.Complete(1024 * 1024)
    fmt.Println(backup)
}
```

Run: `go run exercises/day1/main.go`

### Day 3-4: Error Handling & Interfaces

**1. Error Handling (No Exceptions!)**
```go
// Go uses explicit error returns
func createBackup(name string) (*Backup, error) {
    if name == "" {
        return nil, fmt.Errorf("name cannot be empty")
    }
    return &Backup{Name: name}, nil
}

// Usage - always check errors!
backup, err := createBackup("")
if err != nil {
    fmt.Printf("Error: %v\n", err)
    return
}
// Use backup
```

**Python Comparison:**
```python
# Python uses exceptions
def create_backup(name):
    if not name:
        raise ValueError("name cannot be empty")
    return Backup(name=name)

try:
    backup = create_backup("")
except ValueError as e:
    print(f"Error: {e}")
```

**Go Philosophy**: Errors are values, not exceptions. This makes error handling explicit and visible.

**2. Interfaces (Duck Typing, Statically)**
```go
// Interfaces define behavior
type BackupStorage interface {
    Save(data []byte) error
    Load() ([]byte, error)
}

// S3Storage implements BackupStorage (implicitly!)
type S3Storage struct {
    bucket string
}

func (s *S3Storage) Save(data []byte) error {
    // Implementation
    return nil
}

func (s *S3Storage) Load() ([]byte, error) {
    // Implementation
    return nil, nil
}

// Function accepts any BackupStorage implementation
func performBackup(storage BackupStorage) error {
    data := []byte("backup data")
    return storage.Save(data)
}
```

**Key Insight**: Go interfaces are satisfied implicitly. No need to declare "implements" like in Java or TypeScript.

**3. The Empty Interface**
```go
// interface{} accepts any type (like Python's Any or TS's any)
func printAnything(value interface{}) {
    fmt.Println(value)
}

printAnything("string")
printAnything(42)
printAnything(&Backup{})
```

#### 🎯 Exercise 2: Interfaces and Error Handling

Create `exercises/day3/main.go`:

```go
package main

import (
    "fmt"
    "errors"
)

// Define interface
type Storage interface {
    Store(key string, value []byte) error
    Retrieve(key string) ([]byte, error)
}

// Implementation
type MemoryStorage struct {
    data map[string][]byte
}

func NewMemoryStorage() *MemoryStorage {
    return &MemoryStorage{
        data: make(map[string][]byte),
    }
}

func (m *MemoryStorage) Store(key string, value []byte) error {
    if key == "" {
        return errors.New("key cannot be empty")
    }
    m.data[key] = value
    return nil
}

func (m *MemoryStorage) Retrieve(key string) ([]byte, error) {
    value, ok := m.data[key]
    if !ok {
        return nil, fmt.Errorf("key %s not found", key)
    }
    return value, nil
}

func main() {
    var storage Storage = NewMemoryStorage()

    // Store
    err := storage.Store("backup1", []byte("data"))
    if err != nil {
        fmt.Printf("Error storing: %v\n", err)
        return
    }

    // Retrieve
    data, err := storage.Retrieve("backup1")
    if err != nil {
        fmt.Printf("Error retrieving: %v\n", err)
        return
    }
    fmt.Printf("Retrieved: %s\n", string(data))
}
```

### Day 5-7: Concurrency & Context

**1. Goroutines (Lightweight Threads)**
```go
// Start a goroutine with 'go' keyword
go func() {
    fmt.Println("Running in background")
}()

// Goroutines are like async functions but lighter
// Python: asyncio tasks
// TypeScript: async/await
```

**2. Channels (Communication Between Goroutines)**
```go
// Create channel
ch := make(chan string)

// Send data (blocks until received)
go func() {
    ch <- "backup completed"
}()

// Receive data (blocks until sent)
message := <-ch
fmt.Println(message)
```

**3. Context (Cancellation and Timeouts)**
```go
import "context"

// Context carries deadlines, cancellation signals
func processBackup(ctx context.Context, name string) error {
    // Check if cancelled
    select {
    case <-ctx.Done():
        return ctx.Err()  // Cancelled or timeout
    default:
        // Continue processing
    }

    // Do work...
    return nil
}

// Usage with timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

err := processBackup(ctx, "backup1")
```

**Key Insight**: Context is pervasive in Go. It's used for cancellation, timeouts, and passing request-scoped values.

#### 🎯 Exercise 3: Goroutines and Channels

Create `exercises/day5/main.go`:

```go
package main

import (
    "fmt"
    "time"
)

type BackupResult struct {
    Name string
    Size int64
    Err  error
}

func performBackup(name string, results chan<- BackupResult) {
    // Simulate backup
    time.Sleep(2 * time.Second)

    results <- BackupResult{
        Name: name,
        Size: 1024 * 1024,
        Err:  nil,
    }
}

func main() {
    backups := []string{"db1", "db2", "db3"}
    results := make(chan BackupResult)

    // Start all backups concurrently
    for _, name := range backups {
        go performBackup(name, results)
    }

    // Collect results
    for i := 0; i < len(backups); i++ {
        result := <-results
        if result.Err != nil {
            fmt.Printf("Backup %s failed: %v\n", result.Name, result.Err)
        } else {
            fmt.Printf("Backup %s completed: %d bytes\n",
                result.Name, result.Size)
        }
    }
}
```

---

## Phase 2: Kubernetes Concepts (Week 2)

### Day 8-9: Kubernetes Architecture

#### Core Concepts

**1. Kubernetes API Objects**

Everything in Kubernetes is an object with:
- **Kind**: Type of object (Pod, Service, BackupConfig)
- **Metadata**: Name, namespace, labels, annotations
- **Spec**: Desired state
- **Status**: Current state

**2. Custom Resource Definitions (CRDs)**

CRDs extend Kubernetes with new object types:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: backupconfigs.backup.karanjakinyanjui.github.io
spec:
  group: backup.karanjakinyanjui.github.io
  names:
    kind: BackupConfig
    plural: backupconfigs
  scope: Namespaced
  versions:
    - name: v1alpha1
      served: true
      storage: true
```

**3. Controllers & Reconciliation Loop**

Controllers watch for changes and reconcile desired state:

```
1. Watch for changes to resources
2. Get current state
3. Compare with desired state
4. Take action to reconcile
5. Update status
6. Repeat
```

#### 🎯 Exercise 4: Explore the Project CRDs

1. **Examine BackupConfig CRD**:
```bash
# Look at the API definition
cat api/v1alpha1/backupconfig_types.go
```

Study:
- How structs map to Kubernetes objects
- Kubebuilder markers (comments starting with `+kubebuilder:`)
- Spec vs Status pattern

2. **Understand the Controller**:
```bash
# Read the BackupConfig controller
cat internal/controller/backupconfig_controller.go
```

Key sections:
- `Reconcile()` function: Main logic
- RBAC markers: Permissions needed
- Owner references: Parent-child relationships

### Day 10-11: Operator Patterns

#### Pattern 1: Level-Triggered Reconciliation

```go
func (r *BackupConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // 1. Fetch the resource
    backupConfig := &backupv1alpha1.BackupConfig{}
    if err := r.Get(ctx, req.NamespacedName, backupConfig); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    // 2. Handle deletion (finalizers)
    if !backupConfig.DeletionTimestamp.IsZero() {
        return r.handleDeletion(ctx, backupConfig)
    }

    // 3. Reconcile to desired state
    // 4. Update status
    // 5. Return result (requeue if needed)

    return ctrl.Result{}, nil
}
```

**Key Insight**: Controllers are level-triggered, not edge-triggered. They should work toward desired state, not react to events.

#### Pattern 2: Owner References

```go
// Set owner reference (parent -> child)
if err := controllerutil.SetControllerReference(backupConfig, backup, r.Scheme); err != nil {
    return err
}
```

Benefits:
- Automatic garbage collection
- Hierarchical resource management
- Clear ownership

#### Pattern 3: Finalizers

```go
// Add finalizer before doing work
if !controllerutil.ContainsFinalizer(obj, finalizerName) {
    controllerutil.AddFinalizer(obj, finalizerName)
    return r.Update(ctx, obj)
}

// On deletion, cleanup then remove finalizer
if !obj.DeletionTimestamp.IsZero() {
    // Cleanup external resources
    cleanup()

    // Remove finalizer
    controllerutil.RemoveFinalizer(obj, finalizerName)
    return r.Update(ctx, obj)
}
```

#### 🎯 Exercise 5: Implement a Simple Reconciler

Create `exercises/day10/controller.go`:

```go
package main

import (
    "context"
    "fmt"
)

// Simplified reconciler pattern
type Reconciler struct {
    desired int
    current int
}

func (r *Reconciler) Reconcile(ctx context.Context) error {
    fmt.Printf("Current: %d, Desired: %d\n", r.current, r.desired)

    // Reconcile logic
    if r.current < r.desired {
        fmt.Println("Scaling up...")
        r.current++
        return fmt.Errorf("not ready, requeue")
    } else if r.current > r.desired {
        fmt.Println("Scaling down...")
        r.current--
        return fmt.Errorf("not ready, requeue")
    }

    fmt.Println("Reconciled!")
    return nil
}

func main() {
    r := &Reconciler{desired: 3, current: 0}
    ctx := context.Background()

    // Simulate reconciliation loop
    for i := 0; i < 5; i++ {
        fmt.Printf("\n--- Reconciliation %d ---\n", i+1)
        if err := r.Reconcile(ctx); err != nil {
            fmt.Printf("Error: %v\n", err)
        } else {
            break
        }
    }
}
```

### Day 12-14: Controller-Runtime Deep Dive

#### The Client

```go
// controller-runtime provides a client abstraction
import "sigs.k8s.io/controller-runtime/pkg/client"

// Get a single object
obj := &v1alpha1.BackupConfig{}
err := r.Client.Get(ctx, types.NamespacedName{
    Name:      "my-backup",
    Namespace: "default",
}, obj)

// List objects
list := &v1alpha1.BackupConfigList{}
err := r.Client.List(ctx, list,
    client.InNamespace("default"),
    client.MatchingLabels{"app": "postgres"},
)

// Create
err := r.Client.Create(ctx, newBackup)

// Update spec
backupConfig.Spec.Paused = true
err := r.Client.Update(ctx, backupConfig)

// Update status
backupConfig.Status.Phase = "Ready"
err := r.Client.Status().Update(ctx, backupConfig)
```

#### Watches and Predicates

```go
// Setup watches
func (r *BackupConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
    return ctrl.NewControllerManagedBy(mgr).
        For(&backupv1alpha1.BackupConfig{}).  // Primary resource
        Owns(&backupv1alpha1.Backup{}).        // Owned resources
        WithEventFilter(predicate.GenerationChangedPredicate{}).
        Complete(r)
}
```

#### 🎯 Exercise 6: Build a Mini-Controller

Study the project controllers:

1. **Read `backupconfig_controller.go`**:
   - How does it schedule backups?
   - How does it handle retention?
   - How are errors handled?

2. **Read `backup_controller.go`**:
   - How does it create Kubernetes Jobs?
   - How does it track job status?
   - How does it update the parent BackupConfig?

3. **Trace a Reconciliation**:
   - Start with a BackupConfig creation
   - Follow through to Backup creation
   - See how Jobs are managed

---

## Phase 3: Production Features (Week 3)

### Day 15-16: Testing

#### Table-Driven Tests (Go Idiom)

```go
func TestBackupValidation(t *testing.T) {
    tests := []struct {
        name    string
        backup  *Backup
        wantErr bool
    }{
        {
            name:    "valid backup",
            backup:  &Backup{Name: "test", Schedule: "0 2 * * *"},
            wantErr: false,
        },
        {
            name:    "invalid schedule",
            backup:  &Backup{Name: "test", Schedule: "invalid"},
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.backup.Validate()
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

#### Controller Testing with Ginkgo/Gomega

```go
import (
    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

var _ = Describe("BackupConfig Controller", func() {
    It("should create backups on schedule", func() {
        ctx := context.Background()

        backupConfig := &v1alpha1.BackupConfig{
            ObjectMeta: metav1.ObjectMeta{
                Name:      "test",
                Namespace: "default",
            },
            Spec: v1alpha1.BackupConfigSpec{
                Schedule: "0 2 * * *",
                // ...
            },
        }

        Expect(k8sClient.Create(ctx, backupConfig)).To(Succeed())

        Eventually(func() bool {
            var backups v1alpha1.BackupList
            err := k8sClient.List(ctx, &backups,
                client.MatchingLabels{"config": "test"})
            return err == nil && len(backups.Items) > 0
        }).Should(BeTrue())
    })
})
```

#### 🎯 Exercise 7: Write Tests

Add tests to `exercises/day15/backup_test.go`:

```go
package main

import (
    "testing"
)

func TestBackupSize(t *testing.T) {
    tests := []struct {
        name     string
        data     []byte
        expected int64
    }{
        {"empty", []byte{}, 0},
        {"small", []byte("hello"), 5},
        {"large", make([]byte, 1024), 1024},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if int64(len(tt.data)) != tt.expected {
                t.Errorf("got %d, want %d", len(tt.data), tt.expected)
            }
        })
    }
}
```

Run: `go test ./exercises/day15/...`

### Day 17-18: Metrics and Observability

#### Prometheus Metrics

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "sigs.k8s.io/controller-runtime/pkg/metrics"
)

var (
    backupTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "backup_total",
            Help: "Total backups created",
        },
        []string{"namespace", "config"},
    )
)

func init() {
    metrics.Registry.MustRegister(backupTotal)
}

// Use in controller
backupTotal.WithLabelValues(namespace, configName).Inc()
```

#### Structured Logging

```go
import (
    "sigs.k8s.io/controller-runtime/pkg/log"
)

func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    log := log.FromContext(ctx)

    log.Info("Starting reconciliation",
        "backupconfig", req.NamespacedName)

    log.Error(err, "Failed to create backup",
        "backup", backupName)

    return ctrl.Result{}, nil
}
```

#### 🎯 Exercise 8: Add Custom Metrics

Study `internal/metrics/metrics.go`:
- How are metrics defined?
- How are they recorded?
- How would you add a new metric for backup failures by type?

### Day 19-21: Advanced Topics

#### Admission Webhooks

Webhooks validate or mutate resources before they're stored:

```go
// Validation
func (r *BackupConfig) ValidateCreate() (admission.Warnings, error) {
    if _, err := cron.ParseStandard(r.Spec.Schedule); err != nil {
        return nil, fmt.Errorf("invalid schedule: %v", err)
    }
    return nil, nil
}

// Defaulting
func (r *BackupConfig) Default() {
    if r.Spec.RetentionPolicy == nil {
        keepLast := int32(7)
        r.Spec.RetentionPolicy = &RetentionPolicy{
            KeepLast: &keepLast,
        }
    }
}
```

#### Leader Election

```go
// In main.go
mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
    LeaderElection:   true,
    LeaderElectionID: "backup-operator-leader",
})
```

Ensures only one operator instance is active.

---

## 🎓 Learning Resources

### Go Language

1. **Tour of Go**: https://go.dev/tour/
2. **Effective Go**: https://go.dev/doc/effective_go
3. **Go by Example**: https://gobyexample.com/

### Kubernetes

1. **Kubernetes Basics**: https://kubernetes.io/docs/tutorials/kubernetes-basics/
2. **CRD Documentation**: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/
3. **Operator Pattern**: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/

### Controller-Runtime

1. **Book**: https://book.kubebuilder.io/
2. **API Docs**: https://pkg.go.dev/sigs.k8s.io/controller-runtime
3. **Examples**: https://github.com/kubernetes-sigs/controller-runtime/tree/main/examples

---

## 🚀 Hands-On Projects

### Week 1: Extend the Operator

Add a new feature:

**Option A**: MySQL Backup Support
- Add MySQL engine support to `backup_controller.go`
- Create appropriate container configuration
- Add validation

**Option B**: Backup Verification
- Add a new `BackupVerification` CRD
- Controller that verifies backup integrity
- Update status with verification results

**Option C**: Notification System
- Add notification configuration to BackupConfig
- Send notifications on backup success/failure
- Support Slack, email, or webhooks

### Week 2: Build Your Own Operator

Ideas:
1. **DatabaseOperator**: Manage database instances
2. **CertificateOperator**: Auto-rotate TLS certificates
3. **CronJobOperator**: Enhanced cron jobs with retries
4. **ConfigSyncOperator**: Sync configs across namespaces

---

## 📝 Key Takeaways for Python/TS Developers

### Language Differences

| Concept | Python | TypeScript | Go |
|---------|--------|------------|-----|
| Type System | Dynamic | Static (optional) | Static (required) |
| Error Handling | Exceptions | try/catch | Explicit errors |
| Concurrency | asyncio | Promises/async | Goroutines/channels |
| OOP | Classes | Classes | Structs + methods |
| Interfaces | Duck typing | Explicit | Implicit |
| Package Management | pip | npm | go modules |
| Testing | pytest | jest | testing package |

### Go Best Practices

1. **Error Handling**: Always check errors
2. **Pointer Receivers**: Use when modifying or large structs
3. **Interface Satisfaction**: Implicit, no declaration needed
4. **Goroutines**: Cheap, use liberally but coordinate with channels
5. **Context**: Pass as first parameter, honor cancellation
6. **Testing**: Table-driven tests are idiomatic
7. **Formatting**: `gofmt` is standard, always use it
8. **Documentation**: Comments above declarations become docs

### Kubernetes Operator Patterns

1. **Reconciliation**: Level-triggered, idempotent
2. **Owner References**: Clear parent-child relationships
3. **Finalizers**: Cleanup external resources
4. **Status Subresource**: Separate spec (desired) from status (observed)
5. **Conditions**: Standard way to report status
6. **Watches**: React to relevant changes only
7. **Metrics**: Expose operational metrics
8. **Leader Election**: High availability

---

## ✅ Progress Checklist

### Week 1: Go Fundamentals
- [ ] Complete Exercise 1: Basic structs and methods
- [ ] Complete Exercise 2: Interfaces and errors
- [ ] Complete Exercise 3: Goroutines and channels
- [ ] Build a simple CLI tool in Go
- [ ] Read Effective Go

### Week 2: Kubernetes & Operators
- [ ] Complete Exercise 4: Study CRD definitions
- [ ] Complete Exercise 5: Simple reconciler
- [ ] Complete Exercise 6: Trace reconciliation
- [ ] Deploy the operator locally
- [ ] Create a BackupConfig and observe behavior

### Week 3: Advanced & Production
- [ ] Complete Exercise 7: Write controller tests
- [ ] Complete Exercise 8: Add custom metrics
- [ ] Implement a new feature
- [ ] Deploy to a real cluster
- [ ] Set up monitoring (Prometheus)

### Bonus: Build Something New
- [ ] Design your own CRD
- [ ] Implement the controller
- [ ] Add tests and metrics
- [ ] Write documentation
- [ ] Share with the community!

---

## 🎉 Conclusion

You've learned:
- Go language fundamentals and idioms
- Kubernetes architecture and CRDs
- Operator pattern and controller-runtime
- Production practices: testing, metrics, webhooks

**Next Steps**:
1. Contribute to open source operators
2. Build operators for your infrastructure
3. Join Kubernetes SIG discussions
4. Share your learnings!

Remember: The best way to learn is by building. Don't just read the code—modify it, break it, fix it, and make it better!

Happy coding! 🚀
