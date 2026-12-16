---
title: "PostgreSQL"
linkTitle: "PostgreSQL"
weight: 40
---

PostgreSQL is an open source, relational database. It's ideal for organisations that need a well organised tabular
datastore. On top of the strict table and columns formats, PostgreSQL also offers solutions for nested datasets with the
native `jsonb` format and advanced set of extensions including [PostGIS](https://postgis.net/), a spatial database
extender for location queries. Aiven for PostgreSQL is the perfect fit for your relational data.

With Aiven Kubernetes Operator, you can manage Aiven for PostgreSQL through the well defined Kubernetes API.

## Prerequisites

* A Kubernetes cluster with Aiven Kubernetes Operator installed using [helm](../installation/helm.md) or [kubectl](../installation/kubectl.md).
* A [Kubernetes Secret with an Aiven authentication token](../authentication.md).

## Create a PostgreSQL instance

1\. Create a file named `pg-sample.yaml` with the following content:

```yaml
apiVersion: aiven.io/v1alpha1
kind: PostgreSQL
metadata:
  name: pg-sample
spec:
  # gets the authentication token from the `aiven-token` Secret
  authSecretRef:
    name: aiven-token
    key: token

  # outputs the PostgreSQL connection on the `pg-connection` Secret
  connInfoSecretTarget:
    name: pg-connection

  # add your Project name here
  project: PROJECT_NAME

  # cloud provider and plan of your choice
  # you can check all of the possibilities here https://aiven.io/pricing
  cloudName: google-europe-west1
  plan: startup-4

  # general Aiven configuration
  maintenanceWindowDow: friday
  maintenanceWindowTime: 23:00:00

  # specific PostgreSQL configuration
  userConfig:
    pg_version: "17"
```

2\. Create the service by applying the configuration:

```shell
kubectl apply -f pg-sample.yaml
```

3\. Review the resource you created with the following command:

```shell
kubectl get postgresqls.aiven.io pg-sample
```

The output is similar to the following:

```{ .shell .no-copy }
NAME        PROJECT        REGION                PLAN        STATE
pg-sample   your-project   google-europe-west1   startup-4   RUNNING
```

The resource can stay in the `REBUILDING` state for a couple of minutes. Once the state changes to `RUNNING`, you are
ready to access it.

## Use the connection Secret

For your convenience, the operator automatically stores the PostgreSQL connection information in a Secret created with
the name specified on the `connInfoSecretTarget` field.

```shell
kubectl describe secret pg-connection
```

The output is similar to the following:

```{ .shell .no-copy }
Name:         pg-connection
Namespace:    default
Annotations:  <none>

Type:  Opaque

Data
====
DATABASE_URI:  107 bytes
PGDATABASE:    9 bytes
PGHOST:        38 bytes
PGPASSWORD:    16 bytes
PGPORT:        5 bytes
PGSSLMODE:     7 bytes
PGUSER:        8 bytes
```

You can use the [jq](https://github.com/jqlang/jq) to quickly decode the Secret:

```shell
kubectl get secret pg-connection -o json | jq '.data | map_values(@base64d)'
```

The output is similar to the following:

```{ .json .no-copy }
{
  "DATABASE_URI": "postgres://avnadmin:<secret-password>@pg-sample-your-project.aivencloud.com:13039/defaultdb?sslmode=require",
  "PGDATABASE": "defaultdb",
  "PGHOST": "pg-sample-your-project.aivencloud.com",
  "PGPASSWORD": "<secret-password>",
  "PGPORT": "13039",
  "PGSSLMODE": "require",
  "PGUSER": "avnadmin"
}
```

## Test the connection

You can verify your PostgreSQL connection from a Kubernetes workload by deploying a Pod that runs the `psql` command.

1\. Create a file named `pod-psql.yaml`

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: psql-test-connection
spec:
  restartPolicy: Never
  containers:
    - image: postgres:17-alpine
      name: postgres
      command: ["psql", "$(DATABASE_URI)", "-c", "SELECT version();"]

      # the pg-connection Secret becomes environment variables
      envFrom:
        - secretRef:
            name: pg-connection
```

It runs once and stops, due to the `restartPolicy: Never` flag.

2\. Create the Pod:

```shell
kubectl apply -f pod-psql.yaml
```

3\. Inspect the log:

```shell
kubectl logs psql-test-connection
```

The output is similar to the following:

```{ .shell .no-copy }
                                           version
---------------------------------------------------------------------------------------------
 PostgreSQL 17.0 on x86_64-pc-linux-gnu, compiled by gcc, a 68c5366192 p 6b9244f01a, 64-bit
(1 row)
```

You have now connected to the PostgreSQL, and executed the `SELECT version();` query.

## Create a PostgreSQL database

The `Database` Kubernetes resource allows you to create a logical database within the PostgreSQL instance.

Create the `pg-database-sample.yaml` file with the following content:

```yaml
apiVersion: aiven.io/v1alpha1
kind: Database
metadata:
  name: pg-database-sample
spec:
  authSecretRef:
    name: aiven-token
    key: token

  # the name of the previously created PostgreSQL instance
  serviceName: pg-sample

  project: PROJECT_NAME
  lcCollate: en_US.UTF-8
  lcCtype: en_US.UTF-8
```

Apply the file with:

```shell
kubectl apply -f pg-database-sample.yaml
```

You can now connect to the `pg-database-sample` using the credentials stored in the `pg-connection` Secret.

## Create a PostgreSQL user

Aiven uses the concept of _service user_ that allows you to create users for different services. You can create one for
the PostgreSQL instance.

1\. Create a file named `pg-service-user.yaml`.

```yaml
apiVersion: aiven.io/v1alpha1
kind: ServiceUser
metadata:
  name: pg-service-user
spec:
  authSecretRef:
    name: aiven-token
    key: token

  connInfoSecretTarget:
    name: pg-service-user-connection

  project: PROJECT_NAME
  serviceName: pg-sample
```

2\. Apply the configuration with the following command.

```shell
kubectl apply -f pg-service-user.yaml
```

The `ServiceUser` resource generates a Secret with connection information, in this case
named `pg-service-user-connection`:

```shell
kubectl get secret pg-service-user-connection -o json | jq '.data | map_values(@base64d)'
```

The output has the connection information of the user, with keys prefixed by `SERVICEUSER_`:

```{ .json .no-copy }
{
  "SERVICEUSER_ACCESS_CERT": "",
  "SERVICEUSER_ACCESS_KEY": "",
  "SERVICEUSER_CA_CERT": "<secret-ca-cert>",
  "SERVICEUSER_HOST": "pg-sample-your-project.aivencloud.com",
  "SERVICEUSER_PASSWORD": "<secret-password>",
  "SERVICEUSER_PORT": "13039",
  "SERVICEUSER_USERNAME": "pg-service-user"
}
```

You can now connect to the PostgreSQL instance using the credentials generated above.

## Create a PostgreSQL connection pool

Connection pooling allows you to maintain very large numbers of connections to a database while minimizing the
consumption of server resources. For more
information, refer to the [connection pooling article](https://aiven.io/docs/products/postgresql/concepts/pg-connection-pooling) in Aiven Docs. Aiven for PostgreSQL uses
PGBouncer for connection pooling.

You can create a connection pool with the `ConnectionPool` resource using the previously created `Database`
and `ServiceUser`:

Create a new file named `pg-connection-pool.yaml` with the following content:

```yaml
apiVersion: aiven.io/v1alpha1
kind: ConnectionPool
metadata:
  name: pg-connection-pool
spec:
  authSecretRef:
    name: aiven-token
    key: token

  connInfoSecretTarget:
    name: pg-connection-pool-connection

  project: PROJECT_NAME
  serviceName: pg-sample
  databaseName: pg-database-sample
  username: pg-service-user
  poolSize: 10
  poolMode: transaction
```

Apply the file with:

```shell
kubectl apply -f pg-connection-pool.yaml
```

The `ConnectionPool` generates a Secret with the connection info using the name from the `connInfoSecretTarget.Name`
field:

```shell
kubectl get secret pg-connection-pool-connection -o json | jq '.data | map_values(@base64d)'
```

The output is similar to the following:

```{ .json .no-copy }
{
  "DATABASE_URI": "postgres://pg-service-user:<secret-password>@pg-sample-you-project.aivencloud.com:13040/pg-connection-pool?sslmode=require",
  "PGDATABASE": "pg-database-sample",
  "PGHOST": "pg-sample-your-project.aivencloud.com",
  "PGPASSWORD": "<secret-password>",
  "PGPORT": "13040",
  "PGSSLMODE": "require",
  "PGUSER": "pg-service-user"
}
```

## Create a PostgreSQL read-only replica

Read-only replicas can be used to reduce the load on the primary service by making read-only queries against the replica service.

To create a read-only replica for a PostgreSQL service, you create a second PostgreSQL service and use [serviceIntegrations](../resources/postgresql.md#spec.serviceIntegrations) to replicate data from your primary service.

The example that follows creates a primary service and a read-only replica.

1\. Create a new file named `pg-read-replica.yaml` with the following:

```yaml
apiVersion: aiven.io/v1alpha1
kind: PostgreSQL
metadata:
  name: primary-pg-service
spec:
  # gets the authentication token from the `aiven-token` Secret
  authSecretRef:
    name: aiven-token
    key: token

  # add your project's name here
  project: PROJECT_NAME

  # add the cloud provider and plan of your choice
  # you can see all of the options at https://aiven.io/pricing
  cloudName: google-europe-west1
  plan: startup-4

  # general Aiven configuration
  maintenanceWindowDow: friday
  maintenanceWindowTime: 23:00:00
  userConfig:
    pg_version: "15"

---
apiVersion: aiven.io/v1alpha1
kind: PostgreSQL
metadata:
  name: read-replica-pg
spec:
  # gets the authentication token from the `aiven-token` Secret
  authSecretRef:
    name: aiven-token
    key: token

  # add your project's name here
  project: PROJECT_NAME

  # add the cloud provider and plan of your choice
  # you can see all of the options at https://aiven.io/pricing
  cloudName: google-europe-west1
  plan: startup-4

  # general Aiven configuration
  maintenanceWindowDow: saturday
  maintenanceWindowTime: 23:00:00
  userConfig:
    pg_version: "15"

  # use the read_replica integration and point it to your primary service
  serviceIntegrations:
    - integrationType: read_replica
      sourceServiceName: primary-pg-service
```

!!! note
    You can create the replica service in a different region or on a different cloud provider.

2\. Apply the configuration with the following command:

```shell
kubectl apply -f pg-read-replica.yaml
```

The output is similar to the following:

```{ .shell .no-copy }
postgresql.aiven.io/primary-pg-service created
postgresql.aiven.io/read-replica-pg created
```

3\. Check the status of the primary service with the following command:

```shell
kubectl get postgresqls.aiven.io primary-pg-service
```

The output is similar to the following:

```{ .shell .no-copy }
NAME                  PROJECT             REGION                PLAN        STATE
primary-pg-service   PROJECT_NAME  google-europe-west1   startup-4   RUNNING
```

The resource can be in the `REBUILDING` state for a few minutes. After the state of the primary service changes to `RUNNING`, the read-only replica is created. You can check the status of the replica using the same command with the name of the replica:

```shell
kubectl get postgresqls.aiven.io read-replica-pg
```
