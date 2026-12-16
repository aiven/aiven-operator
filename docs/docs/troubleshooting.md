---
title: "Troubleshooting"
linkTitle: "Troubleshooting"
weight: 80
---

## Verify operator status

Use the following checks to help you troubleshoot the Aiven Operator for Kubernetes.

Replace `<operator-namespace>` with the namespace the operator is installed in (`aiven-operator-system` for a `kubectl` install).

### Check the Pods

Verify that all the operator Pods are `READY`, and the `STATUS` is `Running`.

```shell
kubectl get pod -n <operator-namespace>
```

The output is similar to the following:

```{ .shell .no-copy }

NAME                                                            READY   STATUS    RESTARTS   AGE
aiven-operator-controller-manager-576d944499-ggttj   1/1     Running   0          12m
```

Verify that the `cert-manager` Pods are also running.

```shell
kubectl get pod -n cert-manager
```

The output has the status:

```{ .shell .no-copy }
NAME                                       READY   STATUS    RESTARTS   AGE
cert-manager-7dd5854bb4-85cpv              1/1     Running   0          76s
cert-manager-cainjector-64c949654c-n2z8l   1/1     Running   0          77s
cert-manager-webhook-6bdffc7c9d-47w6z      1/1     Running   0          76s
```

### Visualize the operator logs

Use the following command to visualize all the logs from the operator.

```shell
kubectl logs -n <operator-namespace> -l control-plane=controller-manager
```

### Verify the operator version

```shell
kubectl get pod -n <operator-namespace> -l control-plane=controller-manager -o jsonpath="{.items[0].spec.containers[0].image}"
```

## Known issues and limitations

We're always working to resolve problems that pop up in Aiven products. If your problem is listed below, we know about
it and are working to fix it. If your problem isn't listed below, report it as an issue.

### cert-manager

#### Issue

The following event appears on the operator Pod:

```{ .shell .no-copy }
MountVolume.SetUp failed for volume "cert" : secret "webhook-server-cert" not found
```

The volume is named `cert` in a `kubectl` install and `webhook-server-cert` in a Helm install; the Secret name is the same.

#### Impact

You cannot run the operator.

#### Solution

Make sure that cert-manager is up and running.

```shell
kubectl get pod -n cert-manager
```

The output shows the status of each cert-manager:

```{ .shell .no-copy }
NAME                                       READY   STATUS    RESTARTS   AGE
cert-manager-7dd5854bb4-85cpv              1/1     Running   0          76s
cert-manager-cainjector-64c949654c-n2z8l   1/1     Running   0          77s
cert-manager-webhook-6bdffc7c9d-47w6z      1/1     Running   0          76s
```

## Resource Reconciliation Behavior

The Aiven Operator keeps reconciling a resource after it is ready. It polls Aiven every `pollInterval` (see the operator's `--poll-interval` flag and the Helm `pollInterval` value) and compares the live state with the spec.

### Changes made outside Kubernetes

For service resources, the fields listed in the [management policy guide](guides/management-policy.md) are restored to the spec value on the next poll, and a service deleted in the Aiven Console is recreated from the spec, unless `powered` is `false`.

To stop the operator from correcting a service, set the `controllers.aiven.io/management-policy: CreateOnly` annotation.

You can check whether a resource has been processed by looking at its annotations:

```shell
kubectl describe <resource-type> <resource-name> -n <namespace>
```

- `controllers.aiven.io/instance-is-running`: the resource is running in Aiven
- `controllers.aiven.io/generation-was-processed`: the latest spec changes have been processed

### ServiceUser or ServiceUserRotation has no connection secret or the secret has the wrong host

`kubectl describe serviceuser <name>` (or `serviceuserrotation <name>`) shows an `Error` condition
with reason `Preconditions` and a `PreconditionsNotMet` warning event such as
`component "pg" with route "privatelink" not found on service "my-pg"`: the service does not expose
the route set in `spec.connInfoSecretRoute`. Establish the PrivateLink connection or set the route
back to `dynamic`. Note that `private` and `public` are not always listed: a service in a project VPC
has no `private` route on any cloud, and most clouds outside a VPC do not list one either; `public`
and `private` are listed only while `public_access` or `private_access` is enabled for that component
in the service's `userConfig`. Selecting an unlisted route waits forever. Even `dynamic` is reported
the same way if the service lists no primary component for it. An existing secret keeps
its previous host until then; for `ServiceUserRotation` the rotation schedule also pauses until the
route is available. The route is re-checked once per poll interval (`--poll-interval`, 10 minutes by
default); to pick it up sooner, force a reconciliation as described below. With
`spec.connInfoSecretRoute` unset, the same situation is reported as in previous releases, with the
message `service component "kafka" not found`.

### How to Force Reconciliation

If you need to force the operator to reconcile a resource (for example, after manually deleting it from Aiven), you have several options:

#### Option 1: Delete and Recreate the Kubernetes Resource

**Note:** The resource will be deleted on the Aiven side and data may be lost when using this approach.

```shell
kubectl delete <resource-type> <resource-name> -n <namespace>
kubectl apply -f your-resource.yaml
```

#### Option 2: Remove the Generation Annotation
Remove the `controllers.aiven.io/generation-was-processed` annotation to force reconciliation without affecting the resource's functionality:
```shell
kubectl annotate <resource-type> <resource-name> -n <namespace> controllers.aiven.io/generation-was-processed-
```

Example:
```shell
kubectl annotate kafkatopic orders-topic -n aiven controllers.aiven.io/generation-was-processed-
```

This is the cleanest approach as it doesn't modify the resource specification or create any side effects.