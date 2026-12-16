# Generic reconciler

Generic `Reconciler[T]` drives most controllers, including `ClickhouseUser`. It wraps common concerns around Aiven resources, status conditions, connection Secrets, events, and requeue logic.

## Overview

The reconciler lives in `controllers/reconciler.go` and works with resources that implement `v1alpha1.AivenManagedObject`. It is configured with:
- `T` - the concrete CR type, for example `*v1alpha1.ClickhouseUser`
- `newAivenGeneratedClient` - factory for the Aiven API client
- `newController` - implementation of `AivenController[T]` with `Observe`, `Create`, `Update`, `Delete`
- `newObj` - constructor for new instances of `T`
- `newSecret` - helper that builds a connection Secret from `SecretDetails`

On each reconcile it:
- on deletion, honors the deletion policy: `Orphan` skips the remote delete and builds no client
- otherwise resolves Kubernetes references, ensures the finalizer and builds the Aiven client
- calls the controller to `Observe`, then `Create` or `Update` if needed
- publishes connection details to Secrets when provided
- sets status conditions and emits Kubernetes events
- requeues in steady state using a fixed poll interval

```mermaid
flowchart TD
  A[Reconcile] --> B[Get object]
  B --> D{Marked for deletion}
  D -->|yes| D1{deletion-policy}
  D1 -->|Orphan| F0[Skip remote delete]
  D1 -->|absent| F1[Build client and delete at Aiven]
  D1 -->|other value| F2[Error condition, keep finalizer]
  F1 --> F3{Delete result}
  F3 -->|Delete returned success or skipped| F[Remove finalizer]
  F3 -->|invalid token and no running annotation| F
  F3 -->|in progress or other error| F4[Keep finalizer and retry]
  F0 --> F
  D -->|no| C[Resolve refs]
  C --> E[Ensure instance finalizer]
  E --> C1[Build client]

  C1 --> G[Observe]
  G --> H{Observe result}
  H -->|error| H1[Handle observe error and set conditions]
  H -->|preconditions not met| H2[Requeue after short delay]
  H -->|ok| I{Resource exists}

  I -->|no| J[Create]
  J --> J1[Publish secrets]
  J1 --> J2[Requeue after pollInterval]

  I -->|yes| K{Up to date}
  K -->|no| K1{management-policy CreateOnly}
  K1 -->|no| L[Update]
  L --> L1[Publish secrets]
  L1 --> L2[Requeue after pollInterval]

  K -->|yes| M[Publish secrets]
  K1 -->|yes| M
  M --> M1[Requeue after pollInterval]
```

## Observe

`Observe` is the first controller callback in the loop. It:
- checks preconditions, for example that the Aiven service exists and is usable
- discovers whether the remote resource exists
- updates status fields that can be derived without mutating Aiven, such as UUIDs
- prepares connection details (`SecretDetails`) to publish when the resource exists

It returns an `Observation` with:
- `ResourceExists` - whether the remote resource currently exists
- `ResourceUpToDate` - whether the remote state is already in sync with the spec
- `SecretDetails` - optional map of connection keys to publish

When `Observe` returns an error:
- powered-off services and other precondition failures surface as `Preconditions` errors, an `Error` condition, and events
- retryable Aiven API errors (for example, 404/5xx) trigger a soft requeue without a hard error
- any other error is treated as a hard error and recorded in an `Error` condition

## Create and Update

When `ResourceExists` is `false`, the reconciler calls `Create`. When it's `true` but `ResourceUpToDate` is `false`, it calls `Update`.

`Create` creates the remote Aiven resource, updates status fields that are known immediately (for example, UUID), and returns a `CreateResult` with `SecretDetails` to publish.

`Update` reconciles differences between spec and remote state on Aiven, keeps status conditions up to date (for example, marks the resource as running), and returns an `UpdateResult` with `SecretDetails` to publish.

On success the reconciler publishes the returned `SecretDetails`, marks the current generation as processed, and schedules the next reconcile after a fixed poll interval.

On failure it sets an `Error` condition with the appropriate reason and emits events such as `UnableToCreateOrUpdateAtAiven` or `UnableToWaitForInstanceToBeRunning`.

### Management policy

The `controllers.aiven.io/management-policy: CreateOnly` annotation turns `Update` off for a resource. When `ResourceUpToDate` is `false`, the reconciler skips `Update` and publishes the `SecretDetails` returned by `Observe`. A new generation is stamped as processed, the stamp it replaces is kept in `controllers.aiven.io/generation-was-applied`, and a `SpecChangeIgnored` warning is emitted once per change, whether a spec edit or a source Secret rotation; an adopted resource that was never applied gets no warning. Drift on an already processed generation is requeued at the poll interval. `Create` still runs for a missing resource and deletion is unaffected. Any value other than `Full` or `CreateOnly` is rejected before `Observe` runs, on every reconcile, and surfaces via an `Error` condition with reason `CreateOrUpdate`. Only a controller that implements `managementPolicySupported` accepts the policy, currently the service controller; on any other kind the annotation, whatever its value, runs as `Full` and a `ManagementPolicyNotSupported` warning is emitted once per change. Removing the annotation or setting it to `Full` restores the kept stamp, so the next reconcile applies the skipped generations.

## Secret publishing

Connection details are published via `publishSecretDetails`:
- If `SecretDetails` is empty, no action is taken.
- If `NoSecret()` on the resource is `true`, the reconciler emits a `ConnInfoSecretCreationDisabled` event and doesn't touch any Secret.
- If the resource doesn't implement `objWithSecret`, secret publishing is skipped.
- Otherwise the reconciler builds the desired Secret using `newSecret(obj, details, addPrefix)`, uses `controllerutil.CreateOrUpdate` to create or update it, applies labels and annotations from `connInfoSecretTarget`, and sets the Secret to be owned by the resource via `SetControllerReference`.

If secret sync fails (for example, the Secret is owned by another controller or the API call fails), the reconciler:
- emits a `Warning` event with reason `CannotPublishConnectionDetails`;
- sets an `Error` condition with reason `ConnInfoSecret`;
- returns a hard error to the caller.

This makes secret ownership and sync problems visible in both events and conditions.

## Finalization and deletion policy

When a resource is marked for deletion, the reconciler enters the `finalize` path:
- If the resource doesn't have the `instanceDeletionFinalizer`, no action is taken.
- If it has the finalizer, the reconciler checks the `controllers.aiven.io/deletion-policy` annotation. If it's absent, the reconciler calls `Delete` on the controller to remove the remote resource. If it's set to `Orphan`, the reconciler skips deletion on Aiven and only removes the finalizer. Any other value is treated as an error and surfaces via an `Error` condition with reason `Delete`.
- Deletion errors are handled carefully: dependency errors (`ErrDeleteDependencies`) cause a soft requeue, transient server errors trigger a requeue for another attempt, and not-found errors and generic failures are recorded as events and conditions.

Once finalization succeeds, the reconciler removes the finalizer so that Kubernetes can delete the resource.
