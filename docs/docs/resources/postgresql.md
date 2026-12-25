---
title: "PostgreSQL"
---

## Prerequisites
	
* A Kubernetes cluster with the operator installed using [helm](../installation/helm.md), [kubectl](../installation/kubectl.md) or [kind](../contributing/developer-guide.md) (for local development).
* A Kubernetes [Secret](../authentication.md) with an Aiven authentication token.

### Required permissions

To create and manage this resource, you must have the appropriate [roles or permissions](https://aiven.io/docs/platform/concepts/permissions).
See the [Aiven documentation](https://aiven.io/docs/platform/howto/manage-permissions) for details on managing permissions.

This resource uses the following API operations, and for each operation, _any_ of the listed permissions is sufficient:

| Operation | Permissions  |
| ----------- | ----------- |
| [ProjectKmsGetCA](https://api.aiven.io/doc/#operation/ProjectKmsGetCA) | `organization:projects:write` |
| [ProjectServiceTagsReplace](https://api.aiven.io/doc/#operation/ProjectServiceTagsReplace) | `service:configuration:write` |
| [ServiceBackupsGet](https://api.aiven.io/doc/#operation/ServiceBackupsGet) | `service:configuration:write` |
| [ServiceCreate](https://api.aiven.io/doc/#operation/ServiceCreate) | `project:services:write` or `role:services:recover` |
| [ServiceDelete](https://api.aiven.io/doc/#operation/ServiceDelete) | `project:services:write` |
| [ServiceGet](https://api.aiven.io/doc/#operation/ServiceGet) | `service:secrets:read` |
| [ServiceTaskCreate](https://api.aiven.io/doc/#operation/ServiceTaskCreate) | `role:services:maintenance` |
| [ServiceTaskGet](https://api.aiven.io/doc/#operation/ServiceTaskGet) | `role:services:maintenance` |
| [ServiceUpdate](https://api.aiven.io/doc/#operation/ServiceUpdate) | `project:services:write` or `role:services:maintenance`, or `role:services:recover`, or `service:configuration:write` |

## Usage example

```yaml linenums="1"
apiVersion: aiven.io/v1alpha1
kind: PostgreSQL
metadata:
  name: my-postgresql
spec:
  authSecretRef:
    name: aiven-token
    key: token

  connInfoSecretTarget:
    name: postgresql-secret
    prefix: MY_SECRET_PREFIX_
    annotations:
      foo: bar
    labels:
      baz: egg

  project: aiven-project-name
  cloudName: google-europe-west1
  plan: startup-4

  maintenanceWindowDow: sunday
  maintenanceWindowTime: 11:00:00
```

Apply the resource with:

```shell
kubectl apply -f example.yaml
```

Verify the newly created `PostgreSQL`:

```shell
kubectl get postgresqls my-postgresql
```

The output is similar to the following:
```shell
Name             Project               Region                 Plan         State      Version      
my-postgresql    aiven-project-name    google-europe-west1    startup-4    RUNNING    <version>    
```

To view the details of the `Secret`, use the following command:
```shell
kubectl describe secret postgresql-secret
```

You can use the [jq](https://github.com/jqlang/jq) to quickly decode the `Secret`:

```shell
kubectl get secret postgresql-secret -o json | jq '.data | map_values(@base64d)'
```

The output is similar to the following:

```{ .json .no-copy }
{
	"POSTGRESQL_HOST": "<secret>",
	"POSTGRESQL_PORT": "<secret>",
	"POSTGRESQL_DATABASE": "<secret>",
	"POSTGRESQL_USER": "<secret>",
	"POSTGRESQL_PASSWORD": "<secret>",
	"POSTGRESQL_SSLMODE": "<secret>",
	"POSTGRESQL_DATABASE_URI": "<secret>",
	"POSTGRESQL_CA_CERT": "<secret>",
}
```

---

## PostgreSQL {: #PostgreSQL }

PostgreSQL is the Schema for the postgresql API.

!!! Info "Exposes secret keys"

    `POSTGRESQL_HOST`, `POSTGRESQL_PORT`, `POSTGRESQL_DATABASE`, `POSTGRESQL_USER`, `POSTGRESQL_PASSWORD`, `POSTGRESQL_SSLMODE`, `POSTGRESQL_DATABASE_URI`, `POSTGRESQL_CA_CERT`.

**Required**

- [`apiVersion`](#apiVersion-property){: name='apiVersion-property'} (string). Value `aiven.io/v1alpha1`.
- [`kind`](#kind-property){: name='kind-property'} (string). Value `PostgreSQL`.
- [`metadata`](#metadata-property){: name='metadata-property'} (object). Data that identifies the object, including a `name` string and optional `namespace`.
- [`spec`](#spec-property){: name='spec-property'} (object). PostgreSQLSpec defines the desired state of postgres instance. See below for [nested schema](#spec).

## spec {: #spec }

_Appears on [`PostgreSQL`](#PostgreSQL)._

PostgreSQLSpec defines the desired state of postgres instance.

**Required**

- [`plan`](#spec.plan-property){: name='spec.plan-property'} (string, MaxLength: 128). Subscription plan.
- [`project`](#spec.project-property){: name='spec.project-property'} (string, Immutable, Pattern: `^[a-zA-Z0-9_-]+$`, MaxLength: 63). Identifies the project this resource belongs to.

**Optional**

- [`authSecretRef`](#spec.authSecretRef-property){: name='spec.authSecretRef-property'} (object). Authentication reference to Aiven token in a secret. See below for [nested schema](#spec.authSecretRef).
- [`cloudName`](#spec.cloudName-property){: name='spec.cloudName-property'} (string, MaxLength: 256). Cloud the service runs in.
- [`connInfoSecretTarget`](#spec.connInfoSecretTarget-property){: name='spec.connInfoSecretTarget-property'} (object). Secret configuration. See below for [nested schema](#spec.connInfoSecretTarget).
- [`connInfoSecretTargetDisabled`](#spec.connInfoSecretTargetDisabled-property){: name='spec.connInfoSecretTargetDisabled-property'} (boolean, Immutable). When true, the secret containing connection information will not be created, defaults to false. This field cannot be changed after resource creation.
- [`disk_space`](#spec.disk_space-property){: name='spec.disk_space-property'} (string, Pattern: `(?i)^[1-9][0-9]*(GiB|G)?$`). The disk space of the service, possible values depend on the service type, the cloud provider and the project.
    Reducing will result in the service re-balancing.
    The removal of this field does not change the value.
- [`maintenanceWindowDow`](#spec.maintenanceWindowDow-property){: name='spec.maintenanceWindowDow-property'} (string, Enum: `monday`, `tuesday`, `wednesday`, `thursday`, `friday`, `saturday`, `sunday`). Day of week when maintenance operations should be performed. One monday, tuesday, wednesday, etc.
- [`maintenanceWindowTime`](#spec.maintenanceWindowTime-property){: name='spec.maintenanceWindowTime-property'} (string, MaxLength: 8). Time of day when maintenance operations should be performed. UTC time in HH:mm:ss format.
- [`migrationSecretSource`](#spec.migrationSecretSource-property){: name='spec.migrationSecretSource-property'} (object). Reference to a Secret containing migration credentials.
    Secret keys must match userConfig.migration JSON field names.
    Mutually exclusive with userConfig.migration.
    Values must not contain leading or trailing whitespace; such values are rejected
    at reconcile time so malformed credentials surface clearly instead of being silently altered. See below for [nested schema](#spec.migrationSecretSource).
- [`powered`](#spec.powered-property){: name='spec.powered-property'} (boolean, Default value: `true`). Determines the power state of the service. When `true` (default), the service is running.
    When `false`, the service is powered off.
    For more information please see [Aiven documentation](https://aiven.io/docs/platform/concepts/service-power-cycle).
    Note that:
    - When set to `false` the annotation `controllers.aiven.io/instance-is-running` is also set to `false`.
    - Services cannot be created in a powered off state. A resource with `powered: false` whose service
      does not exist at Aiven reports an error until `powered` is set to `true`; an existing powered off
      service can be adopted as is.
    - It is highly recommended to not run dependent resources when the service is powered off.
      Creating a new resource or updating an existing resource that depends on a powered off service will result in an error.
      Existing resources will need to be manually recreated after the service is powered on.
    - Existing secrets will not be updated or removed when the service is powered off.
    - For Kafka services with backups: Topic configuration, schemas and connectors are all backed up, but not the data in topics. All topic data is lost on power off.
    - For Kafka services without backups: Topic configurations including all topic data is lost on power off.
- [`projectVPCRef`](#spec.projectVPCRef-property){: name='spec.projectVPCRef-property'} (object). ProjectVPCRef reference to ProjectVPC resource to use its ID as ProjectVPCID automatically. See below for [nested schema](#spec.projectVPCRef).
- [`projectVpcId`](#spec.projectVpcId-property){: name='spec.projectVpcId-property'} (string, MaxLength: 36). Identifier of the VPC the service should be in, if any.
- [`serviceIntegrations`](#spec.serviceIntegrations-property){: name='spec.serviceIntegrations-property'} (array of objects, Immutable, MaxItems: 1). Service integrations to specify when creating a service. Not applied after initial service creation. See below for [nested schema](#spec.serviceIntegrations).
- [`tags`](#spec.tags-property){: name='spec.tags-property'} (object, AdditionalProperties: string). Tags are key-value pairs that allow you to categorize services.
- [`technicalEmails`](#spec.technicalEmails-property){: name='spec.technicalEmails-property'} (array of objects, MaxItems: 10). Defines the email addresses that will receive alerts about upcoming maintenance updates or warnings about service instability. See below for [nested schema](#spec.technicalEmails).
- [`terminationProtection`](#spec.terminationProtection-property){: name='spec.terminationProtection-property'} (boolean). Prevent service from being deleted. It is recommended to have this enabled for all services.
- [`userConfig`](#spec.userConfig-property){: name='spec.userConfig-property'} (object). PostgreSQL specific user configuration options. See below for [nested schema](#spec.userConfig).

## authSecretRef {: #spec.authSecretRef }

_Appears on [`spec`](#spec)._

Authentication reference to Aiven token in a secret.

**Required**

- [`key`](#spec.authSecretRef.key-property){: name='spec.authSecretRef.key-property'} (string, MinLength: 1).
- [`name`](#spec.authSecretRef.name-property){: name='spec.authSecretRef.name-property'} (string, MinLength: 1).

## connInfoSecretTarget {: #spec.connInfoSecretTarget }

_Appears on [`spec`](#spec)._

Secret configuration.

**Required**

- [`name`](#spec.connInfoSecretTarget.name-property){: name='spec.connInfoSecretTarget.name-property'} (string, Immutable). Name of the secret resource to be created. By default, it is equal to the resource name.

**Optional**

- [`annotations`](#spec.connInfoSecretTarget.annotations-property){: name='spec.connInfoSecretTarget.annotations-property'} (object, AdditionalProperties: string). Annotations added to the secret.
- [`labels`](#spec.connInfoSecretTarget.labels-property){: name='spec.connInfoSecretTarget.labels-property'} (object, AdditionalProperties: string). Labels added to the secret.
- [`prefix`](#spec.connInfoSecretTarget.prefix-property){: name='spec.connInfoSecretTarget.prefix-property'} (string). Prefix for the secret's keys.
    Added "as is" without any transformations.
    By default, is equal to the kind name in uppercase + underscore, e.g. `KAFKA_`, `REDIS_`, etc.

## migrationSecretSource {: #spec.migrationSecretSource }

_Appears on [`spec`](#spec)._

Reference to a Secret containing migration credentials.
Secret keys must match userConfig.migration JSON field names.
Mutually exclusive with userConfig.migration.
Values must not contain leading or trailing whitespace; such values are rejected
at reconcile time so malformed credentials surface clearly instead of being silently altered.

**Required**

- [`name`](#spec.migrationSecretSource.name-property){: name='spec.migrationSecretSource.name-property'} (string, MinLength: 1). Name of the Secret containing migration credentials.

**Optional**

- [`deleteAfterMigration`](#spec.migrationSecretSource.deleteAfterMigration-property){: name='spec.migrationSecretSource.deleteAfterMigration-property'} (boolean, Default value: `false`). When true, the operator deletes the referenced Kubernetes Secret after
    migration completes successfully. Defaults to false.
    The field remains mutable post-migration: flipping false→true on a Done
    resource deletes the Secret on the next reconcile.
    Flipping true→false after deletion is a no-op.

## projectVPCRef {: #spec.projectVPCRef }

_Appears on [`spec`](#spec)._

ProjectVPCRef reference to ProjectVPC resource to use its ID as ProjectVPCID automatically.

**Required**

- [`name`](#spec.projectVPCRef.name-property){: name='spec.projectVPCRef.name-property'} (string, MinLength: 1).

**Optional**

- [`namespace`](#spec.projectVPCRef.namespace-property){: name='spec.projectVPCRef.namespace-property'} (string, MinLength: 1).

## serviceIntegrations {: #spec.serviceIntegrations }

_Appears on [`spec`](#spec)._

Service integrations to specify when creating a service. Not applied after initial service creation.

**Required**

- [`integrationType`](#spec.serviceIntegrations.integrationType-property){: name='spec.serviceIntegrations.integrationType-property'} (string, Enum: `read_replica`).
- [`sourceServiceName`](#spec.serviceIntegrations.sourceServiceName-property){: name='spec.serviceIntegrations.sourceServiceName-property'} (string, MinLength: 1, MaxLength: 64).

## technicalEmails {: #spec.technicalEmails }

_Appears on [`spec`](#spec)._

Defines the email addresses that will receive alerts about upcoming maintenance updates or warnings about service instability.

**Required**

- [`email`](#spec.technicalEmails.email-property){: name='spec.technicalEmails.email-property'} (string). Email address.

## userConfig {: #spec.userConfig }

_Appears on [`spec`](#spec)._

PostgreSQL specific user configuration options.

**Optional**

- [`additional_backup_regions`](#spec.userConfig.additional_backup_regions-property){: name='spec.userConfig.additional_backup_regions-property'} (array of strings, MaxItems: 1). Additional Cloud Regions for Backup Replication.
- [`admin_password`](#spec.userConfig.admin_password-property){: name='spec.userConfig.admin_password-property'} (string, Immutable, Pattern: `^[a-zA-Z0-9-_]+$`, MinLength: 8, MaxLength: 256). Custom password for admin user. Defaults to random string. This must be set only when a new service is being created.
- [`admin_username`](#spec.userConfig.admin_username-property){: name='spec.userConfig.admin_username-property'} (string, Immutable, Pattern: `^[_A-Za-z0-9][-._A-Za-z0-9]{0,63}$`, MaxLength: 64). Custom username for admin user. This must be set only when a new service is being created.
- [`backup_hour`](#spec.userConfig.backup_hour-property){: name='spec.userConfig.backup_hour-property'} (integer, Minimum: 0, Maximum: 23). The hour of day (in UTC) when backup for the service is started. New backup is only started if previous backup has already completed.
- [`backup_interval_hours`](#spec.userConfig.backup_interval_hours-property){: name='spec.userConfig.backup_interval_hours-property'} (integer, Enum: `12`, `24`, `3`, `4`, `6`, `8`, Minimum: 3, Maximum: 24). Interval in hours between automatic backups. Minimum value is 3 hours. Must be a divisor of 24 (3, 4, 6, 8, 12, 24). (Applicable to ACU plans only).
- [`backup_minute`](#spec.userConfig.backup_minute-property){: name='spec.userConfig.backup_minute-property'} (integer, Minimum: 0, Maximum: 59). The minute of an hour when backup for the service is started. New backup is only started if previous backup has already completed.
- [`backup_retention_days`](#spec.userConfig.backup_retention_days-property){: name='spec.userConfig.backup_retention_days-property'} (integer, Minimum: 1, Maximum: 30). Number of days to retain automatic backups. Backups older than this value will be automatically deleted. (Applicable to ACU plans only).
- [`enable_ha_replica_dns`](#spec.userConfig.enable_ha_replica_dns-property){: name='spec.userConfig.enable_ha_replica_dns-property'} (boolean). Creates a dedicated read-only DNS that automatically falls back to the primary if standby nodes are unavailable. It switches back when a standby recovers.
- [`enable_ipv6`](#spec.userConfig.enable_ipv6-property){: name='spec.userConfig.enable_ipv6-property'} (boolean). Register AAAA DNS records for the service, and allow IPv6 packets to service ports.
- [`ip_filter`](#spec.userConfig.ip_filter-property){: name='spec.userConfig.ip_filter-property'} (array of objects, MaxItems: 8000). Allow incoming connections from CIDR address block, e.g. `10.20.0.0/16`. See below for [nested schema](#spec.userConfig.ip_filter).
- [`migration`](#spec.userConfig.migration-property){: name='spec.userConfig.migration-property'} (object). Migrate data from existing server. See below for [nested schema](#spec.userConfig.migration).
- [`node_count`](#spec.userConfig.node_count-property){: name='spec.userConfig.node_count-property'} (integer, Minimum: 1, Maximum: 100). Number of nodes for the service.
- [`pg`](#spec.userConfig.pg-property){: name='spec.userConfig.pg-property'} (object). postgresql.conf configuration values. See below for [nested schema](#spec.userConfig.pg).
- [`pg_cron`](#spec.userConfig.pg_cron-property){: name='spec.userConfig.pg_cron-property'} (object). System-wide settings for the pg_cron extension. See below for [nested schema](#spec.userConfig.pg_cron).
- [`pg_qualstats`](#spec.userConfig.pg_qualstats-property){: name='spec.userConfig.pg_qualstats-property'} (object). Deprecated. System-wide settings for the pg_qualstats extension. See below for [nested schema](#spec.userConfig.pg_qualstats).
- [`pg_read_replica`](#spec.userConfig.pg_read_replica-property){: name='spec.userConfig.pg_read_replica-property'} (boolean). Should the service which is being forked be a read replica (deprecated, use read_replica service integration instead).
- [`pg_service_to_fork_from`](#spec.userConfig.pg_service_to_fork_from-property){: name='spec.userConfig.pg_service_to_fork_from-property'} (string, Immutable, Pattern: `^[a-z][-a-z0-9]{0,63}$|^$`, MaxLength: 64). Name of the PG Service from which to fork (deprecated, use service_to_fork_from). This has effect only when a new service is being created.
- [`pg_stat_monitor_enable`](#spec.userConfig.pg_stat_monitor_enable-property){: name='spec.userConfig.pg_stat_monitor_enable-property'} (boolean). Enable the pg_stat_monitor extension. Changing this parameter causes a service restart. When this extension is enabled, pg_stat_statements results for utility commands are unreliable.
- [`pg_stat_plans_enable`](#spec.userConfig.pg_stat_plans_enable-property){: name='spec.userConfig.pg_stat_plans_enable-property'} (boolean). Enable the pg_stat_plans extension. Changing this parameter causes a service restart. Tracks execution plans for SQL queries.
- [`pg_version`](#spec.userConfig.pg_version-property){: name='spec.userConfig.pg_version-property'} (string). Available versions: `14`, `15`, `16`, `17`, `18`, `19`. Newer versions may also be available.
    PostgreSQL major version. Deprecated values: `14`.
- [`pgaudit`](#spec.userConfig.pgaudit-property){: name='spec.userConfig.pgaudit-property'} (object). System-wide settings for the pgaudit extension. See below for [nested schema](#spec.userConfig.pgaudit).
- [`pgbouncer`](#spec.userConfig.pgbouncer-property){: name='spec.userConfig.pgbouncer-property'} (object). PGBouncer connection pooling settings. See below for [nested schema](#spec.userConfig.pgbouncer).
- [`pglookout`](#spec.userConfig.pglookout-property){: name='spec.userConfig.pglookout-property'} (object). System-wide settings for pglookout. See below for [nested schema](#spec.userConfig.pglookout).
- [`private_access`](#spec.userConfig.private_access-property){: name='spec.userConfig.private_access-property'} (object). Allow access to selected service ports from private networks. See below for [nested schema](#spec.userConfig.private_access).
- [`privatelink_access`](#spec.userConfig.privatelink_access-property){: name='spec.userConfig.privatelink_access-property'} (object). Allow access to selected service components through Privatelink. See below for [nested schema](#spec.userConfig.privatelink_access).
- [`project_to_fork_from`](#spec.userConfig.project_to_fork_from-property){: name='spec.userConfig.project_to_fork_from-property'} (string, Immutable, Pattern: `^[a-z][-a-z0-9]{0,63}$|^$`, MaxLength: 63). Name of another project to fork a service from. This has effect only when a new service is being created.
- [`public_access`](#spec.userConfig.public_access-property){: name='spec.userConfig.public_access-property'} (object). Allow access to selected service ports from the public Internet. See below for [nested schema](#spec.userConfig.public_access).
- [`recovery_target_time`](#spec.userConfig.recovery_target_time-property){: name='spec.userConfig.recovery_target_time-property'} (string, Immutable, MaxLength: 32). Recovery target time when forking a service. This has effect only when a new service is being created.
- [`service_log`](#spec.userConfig.service_log-property){: name='spec.userConfig.service_log-property'} (boolean). Store logs for the service so that they are available in the HTTP API and console.
- [`service_to_fork_from`](#spec.userConfig.service_to_fork_from-property){: name='spec.userConfig.service_to_fork_from-property'} (string, Immutable, Pattern: `^[a-z][-a-z0-9]{0,63}$|^$`, MaxLength: 64). Name of another service to fork from. This has effect only when a new service is being created.
- [`shared_buffers_percentage`](#spec.userConfig.shared_buffers_percentage-property){: name='spec.userConfig.shared_buffers_percentage-property'} (number, Minimum: 20, Maximum: 60). Percentage of total RAM that the database server uses for shared memory buffers. Valid range is 20-60 (float), which corresponds to 20% - 60%. This setting adjusts the shared_buffers configuration value. Changing this parameter causes a service restart.
- [`static_ips`](#spec.userConfig.static_ips-property){: name='spec.userConfig.static_ips-property'} (boolean). Use static public IP addresses.
- [`switchover_windows`](#spec.userConfig.switchover_windows-property){: name='spec.userConfig.switchover_windows-property'} (array of objects, MaxItems: 28). See below for [nested schema](#spec.userConfig.switchover_windows).
- [`synchronous_replication`](#spec.userConfig.synchronous_replication-property){: name='spec.userConfig.synchronous_replication-property'} (string, Enum: `off`, `quorum`). This setting is deprecated. Use synchronous_commit instead. Any change to this setting will automatically update synchronous_commit. Setting the value to quorum changes synchronous_commit to remote_write, while setting it to off changes synchronous_commit to off.
- [`timescaledb`](#spec.userConfig.timescaledb-property){: name='spec.userConfig.timescaledb-property'} (object). System-wide settings for the timescaledb extension. See below for [nested schema](#spec.userConfig.timescaledb).
- [`variant`](#spec.userConfig.variant-property){: name='spec.userConfig.variant-property'} (string, Enum: `aiven`, `pg_lake`, `timescale`). Variant of the PostgreSQL service, may affect the features that are exposed by default.
- [`work_mem`](#spec.userConfig.work_mem-property){: name='spec.userConfig.work_mem-property'} (integer, Minimum: 1, Maximum: 1024). Sets the maximum amount of memory to be used by a query operation (such as a sort or hash table) before writing to temporary disk files, in MB. The default is 1MB + 0.075% of total RAM (up to 32MB).

### ip_filter {: #spec.userConfig.ip_filter }

_Appears on [`spec.userConfig`](#spec.userConfig)._

CIDR address block, either as a string, or in a dict with an optional description field.

**Required**

- [`network`](#spec.userConfig.ip_filter.network-property){: name='spec.userConfig.ip_filter.network-property'} (string, MaxLength: 43). CIDR address block.

**Optional**

- [`description`](#spec.userConfig.ip_filter.description-property){: name='spec.userConfig.ip_filter.description-property'} (string, MaxLength: 1024). Description for IP filter list entry.

### migration {: #spec.userConfig.migration }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Migrate data from existing server.

**Required**

- [`host`](#spec.userConfig.migration.host-property){: name='spec.userConfig.migration.host-property'} (string, MaxLength: 255). Hostname or IP address of the server where to migrate data from.
- [`port`](#spec.userConfig.migration.port-property){: name='spec.userConfig.migration.port-property'} (integer, Minimum: 1, Maximum: 65535). Port number of the server where to migrate data from.

**Optional**

- [`dbname`](#spec.userConfig.migration.dbname-property){: name='spec.userConfig.migration.dbname-property'} (string, MaxLength: 63). Database name for bootstrapping the initial connection.
- [`ignore_dbs`](#spec.userConfig.migration.ignore_dbs-property){: name='spec.userConfig.migration.ignore_dbs-property'} (string, MaxLength: 2048). Comma-separated list of databases, which should be ignored during migration (supported by MySQL and PostgreSQL only at the moment).
- [`ignore_roles`](#spec.userConfig.migration.ignore_roles-property){: name='spec.userConfig.migration.ignore_roles-property'} (string, MaxLength: 2048). Comma-separated list of database roles, which should be ignored during migration (supported by PostgreSQL only at the moment).
- [`method`](#spec.userConfig.migration.method-property){: name='spec.userConfig.migration.method-property'} (string, Enum: `dump`, `replication`). The migration method to be used (currently supported only by Redis, MySQL and PostgreSQL service types).
- [`password`](#spec.userConfig.migration.password-property){: name='spec.userConfig.migration.password-property'} (string, MaxLength: 256). Password for authentication with the server where to migrate data from.
- [`ssl`](#spec.userConfig.migration.ssl-property){: name='spec.userConfig.migration.ssl-property'} (boolean). The server where to migrate data from is secured with SSL.
- [`username`](#spec.userConfig.migration.username-property){: name='spec.userConfig.migration.username-property'} (string, MaxLength: 256). User name for authentication with the server where to migrate data from.

### pg {: #spec.userConfig.pg }

_Appears on [`spec.userConfig`](#spec.userConfig)._

postgresql.conf configuration values.

**Optional**

- [`autovacuum_analyze_scale_factor`](#spec.userConfig.pg.autovacuum_analyze_scale_factor-property){: name='spec.userConfig.pg.autovacuum_analyze_scale_factor-property'} (number, Minimum: 0, Maximum: 1). Specifies a fraction of the table size to add to autovacuum_analyze_threshold when deciding whether to trigger an ANALYZE (e.g. `0.2` for 20% of the table size). The default is `0.2`.
- [`autovacuum_analyze_threshold`](#spec.userConfig.pg.autovacuum_analyze_threshold-property){: name='spec.userConfig.pg.autovacuum_analyze_threshold-property'} (integer, Minimum: 0, Maximum: 2147483647). Specifies the minimum number of inserted, updated or deleted tuples needed to trigger an ANALYZE in any one table. The default is `50`.
- [`autovacuum_freeze_max_age`](#spec.userConfig.pg.autovacuum_freeze_max_age-property){: name='spec.userConfig.pg.autovacuum_freeze_max_age-property'} (integer, Minimum: 200000000, Maximum: 1500000000). Specifies the maximum age (in transactions) that a table's pg_class.relfrozenxid field can attain before a VACUUM operation is forced to prevent transaction ID wraparound within the table. The system launches autovacuum processes to prevent wraparound even when autovacuum is otherwise disabled. Changing this parameter causes a service restart.
- [`autovacuum_max_workers`](#spec.userConfig.pg.autovacuum_max_workers-property){: name='spec.userConfig.pg.autovacuum_max_workers-property'} (integer, Minimum: 1, Maximum: 20). Specifies the maximum number of autovacuum processes (other than the autovacuum launcher) that may be running at any one time. The default is `3`. Changing this parameter causes a service restart.
- [`autovacuum_naptime`](#spec.userConfig.pg.autovacuum_naptime-property){: name='spec.userConfig.pg.autovacuum_naptime-property'} (integer, Minimum: 1, Maximum: 86400). Specifies the minimum delay between autovacuum runs on any given database. The delay is measured in seconds. The default is `60`.
- [`autovacuum_vacuum_cost_delay`](#spec.userConfig.pg.autovacuum_vacuum_cost_delay-property){: name='spec.userConfig.pg.autovacuum_vacuum_cost_delay-property'} (integer, Minimum: -1, Maximum: 100). Specifies the cost delay value that will be used in automatic VACUUM operations. If `-1` is specified, the regular vacuum_cost_delay value will be used. The default is `2` (upstream default).
- [`autovacuum_vacuum_cost_limit`](#spec.userConfig.pg.autovacuum_vacuum_cost_limit-property){: name='spec.userConfig.pg.autovacuum_vacuum_cost_limit-property'} (integer, Minimum: -1, Maximum: 10000). Specifies the cost limit value that will be used in automatic VACUUM operations. If `-1` is specified, the regular vacuum_cost_limit value will be used. The default is `-1` (upstream default).
- [`autovacuum_vacuum_scale_factor`](#spec.userConfig.pg.autovacuum_vacuum_scale_factor-property){: name='spec.userConfig.pg.autovacuum_vacuum_scale_factor-property'} (number, Minimum: 0, Maximum: 1). Specifies a fraction of the table size to add to autovacuum_vacuum_threshold when deciding whether to trigger a VACUUM (e.g. `0.2` for 20% of the table size). The default is `0.2`.
- [`autovacuum_vacuum_threshold`](#spec.userConfig.pg.autovacuum_vacuum_threshold-property){: name='spec.userConfig.pg.autovacuum_vacuum_threshold-property'} (integer, Minimum: 0, Maximum: 2147483647). Specifies the minimum number of updated or deleted tuples needed to trigger a VACUUM in any one table. The default is `50`.
- [`bgwriter_delay`](#spec.userConfig.pg.bgwriter_delay-property){: name='spec.userConfig.pg.bgwriter_delay-property'} (integer, Minimum: 10, Maximum: 10000). Specifies the delay between activity rounds for the background writer in milliseconds. The default is `200`.
- [`bgwriter_flush_after`](#spec.userConfig.pg.bgwriter_flush_after-property){: name='spec.userConfig.pg.bgwriter_flush_after-property'} (integer, Minimum: 0, Maximum: 2048). Whenever more than bgwriter_flush_after bytes have been written by the background writer, attempt to force the OS to issue these writes to the underlying storage. Specified in kilobytes. Setting of 0 disables forced writeback. The default is `512`.
- [`bgwriter_lru_maxpages`](#spec.userConfig.pg.bgwriter_lru_maxpages-property){: name='spec.userConfig.pg.bgwriter_lru_maxpages-property'} (integer, Minimum: 0, Maximum: 1073741823). In each round, no more than this many buffers will be written by the background writer. Setting this to zero disables background writing. The default is `100`.
- [`bgwriter_lru_multiplier`](#spec.userConfig.pg.bgwriter_lru_multiplier-property){: name='spec.userConfig.pg.bgwriter_lru_multiplier-property'} (number, Minimum: 0, Maximum: 10). The average recent need for new buffers is multiplied by bgwriter_lru_multiplier to arrive at an estimate of the number that will be needed during the next round, (up to bgwriter_lru_maxpages). 1.0 represents a “just in time” policy of writing exactly the number of buffers predicted to be needed. Larger values provide some cushion against spikes in demand, while smaller values intentionally leave writes to be done by server processes. The default is `2.0`.
- [`deadlock_timeout`](#spec.userConfig.pg.deadlock_timeout-property){: name='spec.userConfig.pg.deadlock_timeout-property'} (integer, Minimum: 500, Maximum: 1800000). This is the amount of time, in milliseconds, to wait on a lock before checking to see if there is a deadlock condition. The default is `1000` (upstream default).
- [`default_toast_compression`](#spec.userConfig.pg.default_toast_compression-property){: name='spec.userConfig.pg.default_toast_compression-property'} (string, Enum: `lz4`, `pglz`). Specifies the default TOAST compression method for values of compressible columns. The default is `lz4`. Only available for PostgreSQL 14+.
- [`idle_in_transaction_session_timeout`](#spec.userConfig.pg.idle_in_transaction_session_timeout-property){: name='spec.userConfig.pg.idle_in_transaction_session_timeout-property'} (integer, Minimum: 0, Maximum: 604800000). Time out sessions with open transactions after this number of milliseconds.
- [`io_combine_limit`](#spec.userConfig.pg.io_combine_limit-property){: name='spec.userConfig.pg.io_combine_limit-property'} (integer, Minimum: 1, Maximum: 32). EXPERIMENTAL: Controls the largest I/O size in operations that combine I/O in 8kB units. Version 17 and up only.
- [`io_max_combine_limit`](#spec.userConfig.pg.io_max_combine_limit-property){: name='spec.userConfig.pg.io_max_combine_limit-property'} (integer, Minimum: 1, Maximum: 128). EXPERIMENTAL: Controls the largest I/O size in operations that combine I/O in 8kB units, and silently limits the user-settable parameter io_combine_limit. Version 18 and up only. Changing this parameter causes a service restart.
- [`io_max_concurrency`](#spec.userConfig.pg.io_max_concurrency-property){: name='spec.userConfig.pg.io_max_concurrency-property'} (integer, Minimum: -1, Maximum: 1024). EXPERIMENTAL: Controls the maximum number of I/O operations that one process can execute simultaneously. Version 18 and up only. Changing this parameter causes a service restart.
- [`io_method`](#spec.userConfig.pg.io_method-property){: name='spec.userConfig.pg.io_method-property'} (string, Enum: `io_uring`, `sync`, `worker`). EXPERIMENTAL: Controls the maximum number of I/O operations that one process can execute simultaneously. Version 18 and up only. Changing this parameter causes a service restart.
- [`io_workers`](#spec.userConfig.pg.io_workers-property){: name='spec.userConfig.pg.io_workers-property'} (integer, Minimum: 1, Maximum: 32). EXPERIMENTAL: Number of IO worker processes, for io_method=worker. Version 18 and up only.
- [`jit`](#spec.userConfig.pg.jit-property){: name='spec.userConfig.pg.jit-property'} (boolean). Controls system-wide use of Just-in-Time Compilation (JIT).
- [`log_autovacuum_min_duration`](#spec.userConfig.pg.log_autovacuum_min_duration-property){: name='spec.userConfig.pg.log_autovacuum_min_duration-property'} (integer, Minimum: -1, Maximum: 2147483647). Causes each action executed by autovacuum to be logged if it ran for at least the specified number of milliseconds. Setting this to zero logs all autovacuum actions. Minus-one disables logging autovacuum actions. The default is `1000`.
- [`log_error_verbosity`](#spec.userConfig.pg.log_error_verbosity-property){: name='spec.userConfig.pg.log_error_verbosity-property'} (string, Enum: `DEFAULT`, `TERSE`, `VERBOSE`). Controls the amount of detail written in the server log for each message that is logged.
- [`log_line_prefix`](#spec.userConfig.pg.log_line_prefix-property){: name='spec.userConfig.pg.log_line_prefix-property'} (string, Enum: `'%m [%p] %q[user=%u,db=%d,app=%a] '`, `'%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h '`, `'pid=%p,user=%u,db=%d,app=%a,client=%h '`, `'pid=%p,user=%u,db=%d,app=%a,client=%h,txid=%x,qid=%Q '`). Choose from one of the available log formats.
- [`log_min_duration_statement`](#spec.userConfig.pg.log_min_duration_statement-property){: name='spec.userConfig.pg.log_min_duration_statement-property'} (integer, Minimum: -1, Maximum: 86400000). Log statements that take more than this number of milliseconds to run, -1 disables.
- [`log_temp_files`](#spec.userConfig.pg.log_temp_files-property){: name='spec.userConfig.pg.log_temp_files-property'} (integer, Minimum: -1, Maximum: 2147483647). Log statements for each temporary file created larger than this number of kilobytes, -1 disables.
- [`max_connections`](#spec.userConfig.pg.max_connections-property){: name='spec.userConfig.pg.max_connections-property'} (integer, Minimum: 25, Maximum: 60000). Sets the PostgreSQL maximum number of concurrent connections to the database server. For services with a read replica, first increase the read replica's value. After the change is applied to the replica, you can increase the primary service's value. Changing this parameter causes a service restart.
- [`max_files_per_process`](#spec.userConfig.pg.max_files_per_process-property){: name='spec.userConfig.pg.max_files_per_process-property'} (integer, Minimum: 1000, Maximum: 4096). PostgreSQL maximum number of files that can be open per process. The default is `1000` (upstream default). Changing this parameter causes a service restart.
- [`max_locks_per_transaction`](#spec.userConfig.pg.max_locks_per_transaction-property){: name='spec.userConfig.pg.max_locks_per_transaction-property'} (integer, Minimum: 64, Maximum: 6400). PostgreSQL maximum locks per transaction. Changing this parameter causes a service restart.
- [`max_logical_replication_workers`](#spec.userConfig.pg.max_logical_replication_workers-property){: name='spec.userConfig.pg.max_logical_replication_workers-property'} (integer, Minimum: 4, Maximum: 256). PostgreSQL maximum logical replication workers (taken from the pool defined by max_worker_processes). The default is `4` (upstream default). Changing this parameter causes a service restart.
- [`max_parallel_workers`](#spec.userConfig.pg.max_parallel_workers-property){: name='spec.userConfig.pg.max_parallel_workers-property'} (integer, Minimum: 0, Maximum: 96). Sets the maximum number of workers that the system can support for parallel queries. The default is `8` (upstream default).
- [`max_parallel_workers_per_gather`](#spec.userConfig.pg.max_parallel_workers_per_gather-property){: name='spec.userConfig.pg.max_parallel_workers_per_gather-property'} (integer, Minimum: 0, Maximum: 96). Sets the maximum number of workers that can be started by a single Gather or Gather Merge node. The default is `2` (upstream default).
- [`max_pred_locks_per_transaction`](#spec.userConfig.pg.max_pred_locks_per_transaction-property){: name='spec.userConfig.pg.max_pred_locks_per_transaction-property'} (integer, Minimum: 64, Maximum: 5120). PostgreSQL maximum predicate locks per transaction. The default is `64` (upstream default). Changing this parameter causes a service restart.
- [`max_prepared_transactions`](#spec.userConfig.pg.max_prepared_transactions-property){: name='spec.userConfig.pg.max_prepared_transactions-property'} (integer, Minimum: 0, Maximum: 10000). PostgreSQL maximum prepared transactions. The default is `0`. Changing this parameter causes a service restart.
- [`max_replication_slots`](#spec.userConfig.pg.max_replication_slots-property){: name='spec.userConfig.pg.max_replication_slots-property'} (integer, Minimum: 8, Maximum: 256). PostgreSQL maximum replication slots. The default is `20`. Changing this parameter causes a service restart.
- [`max_slot_wal_keep_size`](#spec.userConfig.pg.max_slot_wal_keep_size-property){: name='spec.userConfig.pg.max_slot_wal_keep_size-property'} (integer, Minimum: -1, Maximum: 2147483647). PostgreSQL maximum WAL size (MB) reserved for replication slots. If `-1` is specified, replication slots may retain an unlimited amount of WAL files. The default is `-1` (upstream default). wal_keep_size minimum WAL size setting takes precedence over this.
- [`max_stack_depth`](#spec.userConfig.pg.max_stack_depth-property){: name='spec.userConfig.pg.max_stack_depth-property'} (integer, Minimum: 2097152, Maximum: 6291456). Maximum depth of the stack in bytes. The default is `2097152` (upstream default).
- [`max_standby_archive_delay`](#spec.userConfig.pg.max_standby_archive_delay-property){: name='spec.userConfig.pg.max_standby_archive_delay-property'} (integer, Minimum: 1, Maximum: 43200000). Max standby archive delay in milliseconds. The default is `30000` (upstream default).
- [`max_standby_streaming_delay`](#spec.userConfig.pg.max_standby_streaming_delay-property){: name='spec.userConfig.pg.max_standby_streaming_delay-property'} (integer, Minimum: 1, Maximum: 43200000). Max standby streaming delay in milliseconds. The default is `30000` (upstream default).
- [`max_sync_workers_per_subscription`](#spec.userConfig.pg.max_sync_workers_per_subscription-property){: name='spec.userConfig.pg.max_sync_workers_per_subscription-property'} (integer, Minimum: 2, Maximum: 8). Maximum number of synchronization workers per subscription. The default is `2`.
- [`max_wal_senders`](#spec.userConfig.pg.max_wal_senders-property){: name='spec.userConfig.pg.max_wal_senders-property'} (integer, Minimum: 20, Maximum: 256). PostgreSQL maximum WAL senders. The default is `20`. Changing this parameter causes a service restart.
- [`max_worker_processes`](#spec.userConfig.pg.max_worker_processes-property){: name='spec.userConfig.pg.max_worker_processes-property'} (integer, Minimum: 8, Maximum: 288). Sets the maximum number of background processes that the system can support. The default is `8` (`10 + number of CPU cores` on pg_lake services). Changing this parameter causes a service restart.
- [`password_encryption`](#spec.userConfig.pg.password_encryption-property){: name='spec.userConfig.pg.password_encryption-property'} (string, Enum: `md5`, `scram-sha-256`). Chooses the algorithm for encrypting passwords.
- [`pg_partman_bgw.interval`](#spec.userConfig.pg.pg_partman_bgw.interval-property){: name='spec.userConfig.pg.pg_partman_bgw.interval-property'} (integer, Minimum: 3600, Maximum: 604800). Sets the time interval in seconds to run pg_partman's scheduled tasks. The default is `3600`.
- [`pg_partman_bgw.role`](#spec.userConfig.pg.pg_partman_bgw.role-property){: name='spec.userConfig.pg.pg_partman_bgw.role-property'} (string, Pattern: `^[_A-Za-z0-9][-._A-Za-z0-9]{0,63}$`, MaxLength: 64). Controls which role to use for pg_partman's scheduled background tasks.
- [`pg_stat_monitor.pgsm_enable_query_plan`](#spec.userConfig.pg.pg_stat_monitor.pgsm_enable_query_plan-property){: name='spec.userConfig.pg.pg_stat_monitor.pgsm_enable_query_plan-property'} (boolean). Enables or disables query plan monitoring. Only available for PostgreSQL 13+.
- [`pg_stat_monitor.pgsm_max_buckets`](#spec.userConfig.pg.pg_stat_monitor.pgsm_max_buckets-property){: name='spec.userConfig.pg.pg_stat_monitor.pgsm_max_buckets-property'} (integer, Minimum: 1, Maximum: 10). Sets the maximum number of buckets. Changing this parameter causes a service restart. Only available for PostgreSQL 13+.
- [`pg_stat_plans.track`](#spec.userConfig.pg.pg_stat_plans.track-property){: name='spec.userConfig.pg.pg_stat_plans.track-property'} (string, Enum: `all`, `none`, `top`). Controls which statements' plans are tracked. Specify top to track top-level statements (those issued directly by clients), all to also track nested statements (such as statements invoked within functions), or none to disable plan tracking. The default is `top`.
- [`pg_stat_statements.track`](#spec.userConfig.pg.pg_stat_statements.track-property){: name='spec.userConfig.pg.pg_stat_statements.track-property'} (string, Enum: `all`, `none`, `top`). Controls which statements are counted. Specify top to track top-level statements (those issued directly by clients), all to also track nested statements (such as statements invoked within functions), or none to disable statement statistics collection. The default is `top`.
- [`synchronous_commit`](#spec.userConfig.pg.synchronous_commit-property){: name='spec.userConfig.pg.synchronous_commit-property'} (string, Enum: `local`, `off`, `on`, `remote_apply`, `remote_write`). Sets the current transaction's synchronization level. The default is `off`. This setting takes precedence over `synchronous_replication`.
- [`temp_file_limit`](#spec.userConfig.pg.temp_file_limit-property){: name='spec.userConfig.pg.temp_file_limit-property'} (integer, Minimum: -1, Maximum: 2147483647). PostgreSQL temporary file limit in KiB, -1 for unlimited.
- [`timezone`](#spec.userConfig.pg.timezone-property){: name='spec.userConfig.pg.timezone-property'} (string, Pattern: `^[\w/]*$`, MaxLength: 64). PostgreSQL service timezone.
- [`track_activity_query_size`](#spec.userConfig.pg.track_activity_query_size-property){: name='spec.userConfig.pg.track_activity_query_size-property'} (integer, Minimum: 1024, Maximum: 10240). Specifies the number of bytes reserved to track the currently executing command for each active session. Changing this parameter causes a service restart.
- [`track_commit_timestamp`](#spec.userConfig.pg.track_commit_timestamp-property){: name='spec.userConfig.pg.track_commit_timestamp-property'} (string, Enum: `off`, `on`). Record commit time of transactions. Changing this parameter causes a service restart.
- [`track_functions`](#spec.userConfig.pg.track_functions-property){: name='spec.userConfig.pg.track_functions-property'} (string, Enum: `all`, `none`, `pl`). Enables tracking of function call counts and time used.
- [`track_io_timing`](#spec.userConfig.pg.track_io_timing-property){: name='spec.userConfig.pg.track_io_timing-property'} (string, Enum: `off`, `on`). Enables timing of database I/O calls. The default is `off`. When on, it will repeatedly query the operating system for the current time, which may cause significant overhead on some platforms.
- [`wal_sender_timeout`](#spec.userConfig.pg.wal_sender_timeout-property){: name='spec.userConfig.pg.wal_sender_timeout-property'} (integer). Terminate replication connections that are inactive for longer than this amount of time, in milliseconds. Setting this value to zero disables the timeout.
- [`wal_writer_delay`](#spec.userConfig.pg.wal_writer_delay-property){: name='spec.userConfig.pg.wal_writer_delay-property'} (integer, Minimum: 10, Maximum: 200). WAL flush interval in milliseconds. The default is `200`. Setting this parameter to a lower value may negatively impact performance.

### pg_cron {: #spec.userConfig.pg_cron }

_Appears on [`spec.userConfig`](#spec.userConfig)._

System-wide settings for the pg_cron extension.

**Required**

- [`max_running_jobs`](#spec.userConfig.pg_cron.max_running_jobs-property){: name='spec.userConfig.pg_cron.max_running_jobs-property'} (integer, Minimum: 1, Maximum: 287). Maximum number of pg_cron jobs that can run concurrently. Only applied to services with the granite service architecture; legacy services accept the value but do not apply it. When omitted, PostgreSQL applies the pg_cron default for the active scheduler mode. Must not exceed max_worker_processes minus one. Changing this parameter causes a service restart.

### pg_qualstats {: #spec.userConfig.pg_qualstats }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Deprecated. System-wide settings for the pg_qualstats extension.

**Optional**

- [`enabled`](#spec.userConfig.pg_qualstats.enabled-property){: name='spec.userConfig.pg_qualstats.enabled-property'} (boolean). Deprecated. Enable / Disable pg_qualstats.
- [`min_err_estimate_num`](#spec.userConfig.pg_qualstats.min_err_estimate_num-property){: name='spec.userConfig.pg_qualstats.min_err_estimate_num-property'} (integer, Minimum: 0). Deprecated. Error estimation num threshold to save quals.
- [`min_err_estimate_ratio`](#spec.userConfig.pg_qualstats.min_err_estimate_ratio-property){: name='spec.userConfig.pg_qualstats.min_err_estimate_ratio-property'} (integer, Minimum: 0). Deprecated. Error estimation ratio threshold to save quals.
- [`track_constants`](#spec.userConfig.pg_qualstats.track_constants-property){: name='spec.userConfig.pg_qualstats.track_constants-property'} (boolean). Deprecated. Enable / Disable pg_qualstats constants tracking.
- [`track_pg_catalog`](#spec.userConfig.pg_qualstats.track_pg_catalog-property){: name='spec.userConfig.pg_qualstats.track_pg_catalog-property'} (boolean). Deprecated. Track quals on system catalogs too.

### pgaudit {: #spec.userConfig.pgaudit }

_Appears on [`spec.userConfig`](#spec.userConfig)._

System-wide settings for the pgaudit extension.

**Optional**

- [`feature_enabled`](#spec.userConfig.pgaudit.feature_enabled-property){: name='spec.userConfig.pgaudit.feature_enabled-property'} (boolean). Enable pgaudit extension. When enabled, pgaudit extension will be automatically installed.Otherwise, extension will be uninstalled but auditing configurations will be preserved.
- [`log`](#spec.userConfig.pgaudit.log-property){: name='spec.userConfig.pgaudit.log-property'} (array of strings). Specifies which classes of statements will be logged by session audit logging.
- [`log_catalog`](#spec.userConfig.pgaudit.log_catalog-property){: name='spec.userConfig.pgaudit.log_catalog-property'} (boolean). Specifies that session logging should be enabled in the case where all relations in a statement are in pg_catalog.
- [`log_client`](#spec.userConfig.pgaudit.log_client-property){: name='spec.userConfig.pgaudit.log_client-property'} (boolean). Specifies whether log messages will be visible to a client process such as psql.
- [`log_level`](#spec.userConfig.pgaudit.log_level-property){: name='spec.userConfig.pgaudit.log_level-property'} (string, Enum: `debug1`, `debug2`, `debug3`, `debug4`, `debug5`, `info`, `log`, `notice`, `warning`). Specifies the log level that will be used for log entries.
- [`log_max_string_length`](#spec.userConfig.pgaudit.log_max_string_length-property){: name='spec.userConfig.pgaudit.log_max_string_length-property'} (integer, Minimum: -1, Maximum: 102400). Crop parameters representation and whole statements if they exceed this threshold. A (default) value of -1 disable the truncation.
- [`log_nested_statements`](#spec.userConfig.pgaudit.log_nested_statements-property){: name='spec.userConfig.pgaudit.log_nested_statements-property'} (boolean). This GUC allows to turn off logging nested statements, that is, statements that are executed as part of another ExecutorRun.
- [`log_parameter`](#spec.userConfig.pgaudit.log_parameter-property){: name='spec.userConfig.pgaudit.log_parameter-property'} (boolean). Specifies that audit logging should include the parameters that were passed with the statement.
- [`log_parameter_max_size`](#spec.userConfig.pgaudit.log_parameter_max_size-property){: name='spec.userConfig.pgaudit.log_parameter_max_size-property'} (integer). Specifies that parameter values longer than this setting (in bytes) should not be logged, but replaced with <long param suppressed>.
- [`log_relation`](#spec.userConfig.pgaudit.log_relation-property){: name='spec.userConfig.pgaudit.log_relation-property'} (boolean). Specifies whether session audit logging should create a separate log entry for each relation (TABLE, VIEW, etc.) referenced in a SELECT or DML statement.
- [`log_rows`](#spec.userConfig.pgaudit.log_rows-property){: name='spec.userConfig.pgaudit.log_rows-property'} (boolean). Log Rows.
- [`log_statement`](#spec.userConfig.pgaudit.log_statement-property){: name='spec.userConfig.pgaudit.log_statement-property'} (boolean). Specifies whether logging will include the statement text and parameters (if enabled).
- [`log_statement_once`](#spec.userConfig.pgaudit.log_statement_once-property){: name='spec.userConfig.pgaudit.log_statement_once-property'} (boolean). Specifies whether logging will include the statement text and parameters with the first log entry for a statement/substatement combination or with every entry.
- [`role`](#spec.userConfig.pgaudit.role-property){: name='spec.userConfig.pgaudit.role-property'} (string, Pattern: `^[_A-Za-z0-9][-._A-Za-z0-9]{0,63}$`, MaxLength: 64). Specifies the master role to use for object audit logging.

### pgbouncer {: #spec.userConfig.pgbouncer }

_Appears on [`spec.userConfig`](#spec.userConfig)._

PGBouncer connection pooling settings.

**Optional**

- [`autodb_idle_timeout`](#spec.userConfig.pgbouncer.autodb_idle_timeout-property){: name='spec.userConfig.pgbouncer.autodb_idle_timeout-property'} (integer, Minimum: 0, Maximum: 86400). If the automatically created database pools have been unused this many seconds, they are freed. If 0 then timeout is disabled. [seconds].
- [`autodb_max_db_connections`](#spec.userConfig.pgbouncer.autodb_max_db_connections-property){: name='spec.userConfig.pgbouncer.autodb_max_db_connections-property'} (integer, Minimum: 0, Maximum: 2147483647). Do not allow more than this many server connections per database (regardless of user). Setting it to 0 means unlimited.
- [`autodb_pool_mode`](#spec.userConfig.pgbouncer.autodb_pool_mode-property){: name='spec.userConfig.pgbouncer.autodb_pool_mode-property'} (string, Enum: `session`, `statement`, `transaction`). PGBouncer pool mode.
- [`autodb_pool_size`](#spec.userConfig.pgbouncer.autodb_pool_size-property){: name='spec.userConfig.pgbouncer.autodb_pool_size-property'} (integer, Minimum: 0, Maximum: 10000). If non-zero then create automatically a pool of that size per user when a pool doesn't exist.
- [`ignore_startup_parameters`](#spec.userConfig.pgbouncer.ignore_startup_parameters-property){: name='spec.userConfig.pgbouncer.ignore_startup_parameters-property'} (array of strings, MaxItems: 32). List of parameters to ignore when given in startup packet.
- [`max_prepared_statements`](#spec.userConfig.pgbouncer.max_prepared_statements-property){: name='spec.userConfig.pgbouncer.max_prepared_statements-property'} (integer, Minimum: 0, Maximum: 3000). PgBouncer tracks protocol-level named prepared statements related commands sent by the client in transaction and statement pooling modes when max_prepared_statements is set to a non-zero value. Setting it to 0 disables prepared statements. max_prepared_statements defaults to 100, and its maximum is 3000.
- [`min_pool_size`](#spec.userConfig.pgbouncer.min_pool_size-property){: name='spec.userConfig.pgbouncer.min_pool_size-property'} (integer, Minimum: 0, Maximum: 10000). Add more server connections to pool if below this number. Improves behavior when usual load comes suddenly back after period of total inactivity. The value is effectively capped at the pool size.
- [`server_connect_timeout`](#spec.userConfig.pgbouncer.server_connect_timeout-property){: name='spec.userConfig.pgbouncer.server_connect_timeout-property'} (number, Minimum: 1, Maximum: 86400). If connection and login don’t finish in this amount of time, the connection will be closed. [seconds].
- [`server_idle_timeout`](#spec.userConfig.pgbouncer.server_idle_timeout-property){: name='spec.userConfig.pgbouncer.server_idle_timeout-property'} (integer, Minimum: 0, Maximum: 86400). If a server connection has been idle more than this many seconds it will be dropped. If 0 then timeout is disabled. [seconds].
- [`server_lifetime`](#spec.userConfig.pgbouncer.server_lifetime-property){: name='spec.userConfig.pgbouncer.server_lifetime-property'} (integer, Minimum: 60, Maximum: 86400). The pooler will close an unused server connection that has been connected longer than this. [seconds].
- [`server_login_retry`](#spec.userConfig.pgbouncer.server_login_retry-property){: name='spec.userConfig.pgbouncer.server_login_retry-property'} (number, Minimum: 1, Maximum: 86400). If login to the server failed, because of failure to connect or from authentication, the pooler waits this much before retrying to connect. During the waiting interval, new clients trying to connect to the failing server will get an error immediately without another connection attempt. [seconds].
- [`server_reset_query_always`](#spec.userConfig.pgbouncer.server_reset_query_always-property){: name='spec.userConfig.pgbouncer.server_reset_query_always-property'} (boolean). Run server_reset_query (DISCARD ALL) in all pooling modes.

### pglookout {: #spec.userConfig.pglookout }

_Appears on [`spec.userConfig`](#spec.userConfig)._

System-wide settings for pglookout.

**Required**

- [`max_failover_replication_time_lag`](#spec.userConfig.pglookout.max_failover_replication_time_lag-property){: name='spec.userConfig.pglookout.max_failover_replication_time_lag-property'} (integer, Minimum: 10). Number of seconds of master unavailability before triggering database failover to standby.

### private_access {: #spec.userConfig.private_access }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Allow access to selected service ports from private networks.

**Optional**

- [`pg`](#spec.userConfig.private_access.pg-property){: name='spec.userConfig.private_access.pg-property'} (boolean). Allow clients to connect to pg with a DNS name that always resolves to the service's private IP addresses. Only available in certain network locations.
- [`pgbouncer`](#spec.userConfig.private_access.pgbouncer-property){: name='spec.userConfig.private_access.pgbouncer-property'} (boolean). Allow clients to connect to pgbouncer with a DNS name that always resolves to the service's private IP addresses. Only available in certain network locations.
- [`prometheus`](#spec.userConfig.private_access.prometheus-property){: name='spec.userConfig.private_access.prometheus-property'} (boolean). Allow clients to connect to prometheus with a DNS name that always resolves to the service's private IP addresses. Only available in certain network locations.

### privatelink_access {: #spec.userConfig.privatelink_access }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Allow access to selected service components through Privatelink.

**Optional**

- [`pg`](#spec.userConfig.privatelink_access.pg-property){: name='spec.userConfig.privatelink_access.pg-property'} (boolean). Enable pg.
- [`pgbouncer`](#spec.userConfig.privatelink_access.pgbouncer-property){: name='spec.userConfig.privatelink_access.pgbouncer-property'} (boolean). Enable pgbouncer.
- [`prometheus`](#spec.userConfig.privatelink_access.prometheus-property){: name='spec.userConfig.privatelink_access.prometheus-property'} (boolean). Enable prometheus.

### public_access {: #spec.userConfig.public_access }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Allow access to selected service ports from the public Internet.

**Optional**

- [`pg`](#spec.userConfig.public_access.pg-property){: name='spec.userConfig.public_access.pg-property'} (boolean). Allow clients to connect to pg from the public internet for service nodes that are in a project VPC or another type of private network.
- [`pgbouncer`](#spec.userConfig.public_access.pgbouncer-property){: name='spec.userConfig.public_access.pgbouncer-property'} (boolean). Allow clients to connect to pgbouncer from the public internet for service nodes that are in a project VPC or another type of private network.
- [`prometheus`](#spec.userConfig.public_access.prometheus-property){: name='spec.userConfig.public_access.prometheus-property'} (boolean). Allow clients to connect to prometheus from the public internet for service nodes that are in a project VPC or another type of private network.

### switchover_windows {: #spec.userConfig.switchover_windows }

_Appears on [`spec.userConfig`](#spec.userConfig)._

**Required**

- [`dow`](#spec.userConfig.switchover_windows.dow-property){: name='spec.userConfig.switchover_windows.dow-property'} (string, Enum: `friday`, `monday`, `saturday`, `sunday`, `thursday`, `tuesday`, `wednesday`).
- [`end_time`](#spec.userConfig.switchover_windows.end_time-property){: name='spec.userConfig.switchover_windows.end_time-property'} (string, MinLength: 8, MaxLength: 8).
- [`start_time`](#spec.userConfig.switchover_windows.start_time-property){: name='spec.userConfig.switchover_windows.start_time-property'} (string, MinLength: 8, MaxLength: 8).

### timescaledb {: #spec.userConfig.timescaledb }

_Appears on [`spec.userConfig`](#spec.userConfig)._

System-wide settings for the timescaledb extension.

**Required**

- [`max_background_workers`](#spec.userConfig.timescaledb.max_background_workers-property){: name='spec.userConfig.timescaledb.max_background_workers-property'} (integer, Minimum: 1, Maximum: 4096). The number of background workers for timescaledb operations. You should configure this setting to the sum of your number of databases and the total number of concurrent background workers you want running at any given point in time. Changing this parameter causes a service restart.
