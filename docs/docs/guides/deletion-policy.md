# Deletion Policy

The Aiven Operator provides a deletion policy annotation that prevents deletion of Aiven resources when Kubernetes resources are removed. This feature works with all Aiven operator resources.

## Overview

By default, when you delete an Aiven operator resource (like `PostgreSQL`, `KafkaTopic`, `ServiceUser`, etc.), the operator deletes both the Kubernetes resource and the corresponding Aiven service. The `controllers.aiven.io/deletion-policy: Orphan` annotation allows you to override this behavior and preserve the Aiven resource while removing only the Kubernetes resource.

## Using the Deletion Policy

### Step 1: Add the Annotation

Add the deletion policy annotation to the resource you want to protect:

```yaml
apiVersion: aiven.io/v1alpha1
kind: PostgreSQL  # or any other Aiven resource
metadata:
  name: my-database
  namespace: my-namespace
  annotations:
    controllers.aiven.io/deletion-policy: Orphan
spec:
  # ... existing configuration
```

### Step 2: Delete the Kubernetes Resource

Now you can safely delete the Kubernetes resource:

```bash
kubectl delete postgresql my-database -n my-namespace
```

The Kubernetes resource is deleted, but the Aiven service remains intact and continues running. Kubernetes also deletes the connection Secret. To keep it, delete with orphan propagation instead (see [Connection Secret](#connection-secret)):

```bash
kubectl delete postgresql my-database -n my-namespace --cascade=orphan
```

!!! note "Validating webhooks still apply"
    The deletion policy does not bypass the validating webhooks. With webhooks enabled, `kubectl delete` is rejected for a service with `terminationProtection: true`, and for a `Project` without `accountId` that has an open balance, even under `Orphan`. Set `terminationProtection: false` (or clear the balance) first.

## Connection Secret

`Orphan` keeps only the Aiven resource. The connection Secret is owned by the Kubernetes resource, so Kubernetes deletes it along with that resource, and workloads that read it lose the credentials. Re-creating the resource adopts the Aiven resource and publishes the Secret again, except, for example, when the service is powered off, or for a `ClickhouseUser` without `connInfoSecretSource`, which gets a Secret without the password because the Aiven API does not return it.

Re-creating the resource also applies its spec to the live Aiven resource, reverting changes made outside Kubernetes in the meantime, unless it is a service with the `controllers.aiven.io/management-policy: CreateOnly` annotation (see [Management Policy](management-policy.md)).

To keep the Secret as well, delete the resource with orphan propagation, so Kubernetes removes the owner reference instead of deleting the Secret:

```bash
kubectl delete postgresql my-database -n my-namespace --cascade=orphan
```

!!! warning "`--cascade=orphan` alone does not keep the Aiven resource"
    `--cascade=orphan` keeps only the Secret. Without the [`Orphan` annotation](#step-1-add-the-annotation), the operator still deletes the Aiven resource.

With Argo CD, which prunes with foreground propagation by default, add `PrunePropagationPolicy=orphan` to the Application's `syncPolicy.syncOptions`.

## Termination protection set in the Console

Only `spec.terminationProtection` blocks deletion in Kubernetes. If protection was enabled only in the Aiven Console and the spec leaves it unset, deleting the Kubernetes resource switches it off at Aiven and deletes the service. Set `terminationProtection: true` in the spec, or use `Orphan`, to keep the service.
