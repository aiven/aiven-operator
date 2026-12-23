---
title: "Uninstall"
linkTitle: "Uninstall"
weight: 90
---

# Uninstall

Depending on your installation, you can uninstall the Aiven Operator using Helm or kubectl. 

!!! danger

    Uninstalling the Aiven Operator for Kubernetes can remove the resources created in Aiven, which can result in data loss.
    Removing the CRDs deletes every custom resource of those kinds, and while the operator is still running it
    deletes the matching Aiven resources too. To keep them, set the
    [`controllers.aiven.io/deletion-policy: Orphan` annotation](../guides/deletion-policy.md) on each resource
    before uninstalling. Validating webhooks block deleting a resource with `terminationProtection: true`, but not
    deleting its CRD.

## Uninstall with Helm

1. To get the name of your deployment, run:

```shell
helm list -A
```

The output has the name of each deployment similar to the following:

```{ .shell .no-copy }
NAME                NAMESPACE REVISION UPDATED                                  STATUS   CHART                      APP VERSION
aiven-operator      default   1        2021-09-09 10:56:14.623700249 +0200 CEST deployed aiven-operator-v0.1.0      v0.1.0
aiven-operator-crds default   1        2021-09-09 10:56:05.736411868 +0200 CEST deployed aiven-operator-crds-v0.1.0 v0.1.0
```

2. To remove the operator, run the following. To remove the CRDs as well, read [Remove the CRDs](#remove-the-crds)
   first: one of its options needs the operator running.

```shell
helm uninstall aiven-operator -n <namespace> --wait --cascade=foreground
```

With `--cascade=foreground`, `--wait` returns once the operator Pods are gone, so they cannot act on the next step.

The confirmation message is similar to the following:

```{ .shell .no-copy }
release "aiven-operator" uninstalled
```

3. Before you remove the CRDs chart, check that your release keeps the CRDs:

!!! warning "Older CRDs chart versions delete the CRDs"

    Whether Helm keeps the CRDs depends on the chart version the release currently runs. If the `aiven-operator-crds`
    release was installed with, upgraded to, or rolled back to a chart version older than the one that keeps the CRDs,
    uninstalling it deletes every CRD and every resource. An operator that is running, or that you install again while
    the resources are still `Terminating`, then deletes the matching Aiven resources, except those with the `Orphan`
    [deletion policy](../guides/deletion-policy.md), built-in service users such as `avnadmin`, and the service users
    of a `ServiceUserRotation`. To check, run:

    ```shell
    helm get manifest aiven-operator-crds -n <namespace> | grep -c 'helm.sh/resource-policy: keep'
    ```

    If the count is `0`, upgrade the CRDs chart before uninstalling it.

To remove the CRDs chart, run:

```shell
helm uninstall aiven-operator-crds -n <namespace>
```

Helm keeps the CRDs, so your resources stay in the cluster, and so do the Aiven resources they manage.
The output lists the kept CRDs:

```{ .shell .no-copy }
These resources were kept due to the resource policy:
[CustomResourceDefinition] clickhousedatabases.aiven.io
...
release "aiven-operator-crds" uninstalled
```

The same applies when an upgrade of the CRDs chart no longer includes a kind: its CRD and resources stay, as long as
the release already runs a chart version that keeps the CRDs. Upgrading from an older chart version straight to one
without a kind deletes that kind's CRD and resources: upgrade to a version that still includes it first.

### Remove the CRDs

To remove the CRDs and every resource on purpose, decide first what happens to the Aiven resources:

- **Delete the Aiven resources too:** keep the operator running and delete the CRDs. The operator deletes the Aiven
  resource behind every custom resource, except resources with the `Orphan` deletion policy (remove the
  annotation first to delete them), built-in service users such as `avnadmin`, which Aiven does not let you
  delete, and the service users of a `ServiceUserRotation`. Resources with termination protection stay in
  `Terminating` until you turn it off.

    ```shell
    kubectl get crd -o name | grep '\.aiven\.io$' | xargs kubectl delete
    ```

- **Keep the Aiven resources:** with the operator running, add the
  [deletion policy](../guides/deletion-policy.md) annotation to every resource first, for each kind you use,
  then delete the CRDs as above:

    ```shell
    kubectl annotate <kind> --all -A controllers.aiven.io/deletion-policy=Orphan
    ```

Either way, Kubernetes deletes the connection Secrets the resources own, including `ServiceUserRotation`
credentials. Copy the ones your applications still need before you delete the CRDs.

If the operator is already removed, deleting the CRDs leaves the resources in `Terminating`, held by the
`finalizers.aiven.io/delete-remote-resource` finalizer. Removing the finalizer from each resource finishes the
deletion and leaves its Aiven resource in place. Do this before you install the operator again: it deletes the Aiven
resource behind every resource that is still `Terminating`, unless it has the `Orphan` deletion policy. This command
removes all finalizers of the resource; the operator sets only this one:

```shell
kubectl patch <kind> <name> -n <namespace> --type=merge -p '{"metadata":{"finalizers":null}}'
```

### Reinstall

The kept CRDs still belong to the uninstalled release. Install the CRDs chart again with the same release name and
namespace. To use another release name or namespace, add `--take-ownership` (Helm 3.17 or later):

```shell
helm install <release-name> aiven/aiven-operator-crds -n <namespace> --take-ownership
```

## Uninstall with kubectl

To uninstall the operator, run:

```shell
kubectl delete -f https://github.com/aiven/aiven-operator/releases/download/vX.Y.Z/deployment.yaml
```

Where `vX.Y.Z` is the version of the operator you installed.

!!! danger

    `deployment.yaml` includes the CRDs, so this command also deletes them and every resource, and the operator,
    while it still runs, can delete the matching Aiven resources. To keep the Aiven resources, add the
    [deletion policy](../guides/deletion-policy.md) annotation to every resource first.

## Expired tokens

Aiven resources need to have an accompanying secret that contains the token that is used to authorize the manipulation of that resource.
If that token expired then you will not be able to delete the custom resource and deletion will also hang until the situation is resolved.
The recommended approach to deal with that situation is to patch a valid token into the secret again so that proper cleanup of aiven resources can take place.

## Hanging deletions

To protect the Secrets that the operator is using from deletion, it adds the [finalizer](https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/) `finalizers.aiven.io/needed-to-delete-services` to the Secrets.
This solves a race condition that happens when deleting a namespace, where there is a possibility of the Secret getting deleted before the resource that uses it.
When the controller is deleted it may not cleanup the finalizers from all Secrets.
If there is a Secret with this finalizer blocking deletion of a namespace, you can remove the finalizer.

To remove a finalizer, run:

```shell
kubectl get secret <offending-secret> -o json \
  | jq '.metadata.finalizers -= ["finalizers.aiven.io/needed-to-delete-services"]' \
  | kubectl replace -f -
```

This removes only the operator's finalizer and keeps any others on the Secret.
