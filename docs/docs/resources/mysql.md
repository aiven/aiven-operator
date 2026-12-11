---
title: "MySQL"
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
| [ServiceUpdate](https://api.aiven.io/doc/#operation/ServiceUpdate) | `project:services:write` or `role:services:maintenance`, or `role:services:recover`, or `service:configuration:write` |

## Usage example

```yaml linenums="1"
apiVersion: aiven.io/v1alpha1
kind: MySQL
metadata:
  name: my-mysql
spec:
  authSecretRef:
    name: aiven-token
    key: token

  connInfoSecretTarget:
    name: mysql-secret
    prefix: MY_SECRET_PREFIX_
    annotations:
      foo: bar
    labels:
      baz: egg

  project: my-aiven-project
  cloudName: google-europe-west1
  plan: business-4

  maintenanceWindowDow: sunday
  maintenanceWindowTime: 11:00:00

  userConfig:
    backup_hour: 17
    backup_minute: 11
    ip_filter:
      - network: 0.0.0.0
        description: whatever
      - network: 10.20.0.0/16
```

Apply the resource with:

```shell
kubectl apply -f example.yaml
```

Verify the newly created `MySQL`:

```shell
kubectl get mysqls my-mysql
```

The output is similar to the following:
```shell
Name        Project             Region                 Plan          State      Version      
my-mysql    my-aiven-project    google-europe-west1    business-4    RUNNING    <version>    
```

To view the details of the `Secret`, use the following command:
```shell
kubectl describe secret mysql-secret
```

You can use the [jq](https://github.com/jqlang/jq) to quickly decode the `Secret`:

```shell
kubectl get secret mysql-secret -o json | jq '.data | map_values(@base64d)'
```

The output is similar to the following:

```{ .json .no-copy }
{
	"MYSQL_HOST": "<secret>",
	"MYSQL_PORT": "<secret>",
	"MYSQL_DATABASE": "<secret>",
	"MYSQL_USER": "<secret>",
	"MYSQL_PASSWORD": "<secret>",
	"MYSQL_SSL_MODE": "<secret>",
	"MYSQL_URI": "<secret>",
	"MYSQL_REPLICA_URI": "<secret>",
	"MYSQL_CA_CERT": "<secret>",
}
```

---

## MySQL {: #MySQL }

MySQL is the Schema for the mysqls API.

!!! Info "Exposes secret keys"

    `MYSQL_HOST`, `MYSQL_PORT`, `MYSQL_DATABASE`, `MYSQL_USER`, `MYSQL_PASSWORD`, `MYSQL_SSL_MODE`, `MYSQL_URI`, `MYSQL_REPLICA_URI`, `MYSQL_CA_CERT`.

**Required**

- [`apiVersion`](#apiVersion-property){: name='apiVersion-property'} (string). Value `aiven.io/v1alpha1`.
- [`kind`](#kind-property){: name='kind-property'} (string). Value `MySQL`.
- [`metadata`](#metadata-property){: name='metadata-property'} (object). Data that identifies the object, including a `name` string and optional `namespace`.
- [`spec`](#spec-property){: name='spec-property'} (object). MySQLSpec defines the desired state of MySQL. See below for [nested schema](#spec).

## spec {: #spec }

_Appears on [`MySQL`](#MySQL)._

MySQLSpec defines the desired state of MySQL.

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
    Values must not contain leading or trailing whitespace; such values are rejected. See below for [nested schema](#spec.migrationSecretSource).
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
- [`userConfig`](#spec.userConfig-property){: name='spec.userConfig-property'} (object). MySQL specific user configuration options. See below for [nested schema](#spec.userConfig).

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
Values must not contain leading or trailing whitespace; such values are rejected.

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

MySQL specific user configuration options.

**Optional**

- [`additional_backup_regions`](#spec.userConfig.additional_backup_regions-property){: name='spec.userConfig.additional_backup_regions-property'} (array of strings, MaxItems: 1). Additional Cloud Regions for Backup Replication.
- [`admin_password`](#spec.userConfig.admin_password-property){: name='spec.userConfig.admin_password-property'} (string, Immutable, Pattern: `^[a-zA-Z0-9-_]+$`, MinLength: 8, MaxLength: 256). Custom password for admin user. Defaults to random string. This must be set only when a new service is being created.
- [`admin_username`](#spec.userConfig.admin_username-property){: name='spec.userConfig.admin_username-property'} (string, Immutable, Pattern: `^[_A-Za-z0-9][-._A-Za-z0-9]{0,63}$`, MaxLength: 64). Custom username for admin user. This must be set only when a new service is being created.
- [`backup_hour`](#spec.userConfig.backup_hour-property){: name='spec.userConfig.backup_hour-property'} (integer, Minimum: 0, Maximum: 23). The hour of day (in UTC) when backup for the service is started. New backup is only started if previous backup has already completed.
- [`backup_minute`](#spec.userConfig.backup_minute-property){: name='spec.userConfig.backup_minute-property'} (integer, Minimum: 0, Maximum: 59). The minute of an hour when backup for the service is started. New backup is only started if previous backup has already completed.
- [`binlog_retention_period`](#spec.userConfig.binlog_retention_period-property){: name='spec.userConfig.binlog_retention_period-property'} (integer, Minimum: 600, Maximum: 1814400). By default, the longest retention you can set is 86400 seconds (24 hours). To keep binary logs for longer, up to 1814400 seconds (21 days), contact Aiven support. If the service has enough disk space for the additional binary logs, Aiven raises the limit for the whole project. Warning: reducing this value can make a large batch of binary logs eligible for purge at once. Depending on the volume, this can sometimes stall the MySQL commit path and block writes until the purge completes. To stay on the safe side, prefer lowering the value gradually in small decrements during a low-traffic window rather than dropping it drastically in one step.
- [`ip_filter`](#spec.userConfig.ip_filter-property){: name='spec.userConfig.ip_filter-property'} (array of objects, MaxItems: 8000). Allow incoming connections from CIDR address block, e.g. `10.20.0.0/16`. See below for [nested schema](#spec.userConfig.ip_filter).
- [`migration`](#spec.userConfig.migration-property){: name='spec.userConfig.migration-property'} (object). Migrate data from existing server. See below for [nested schema](#spec.userConfig.migration).
- [`mysql`](#spec.userConfig.mysql-property){: name='spec.userConfig.mysql-property'} (object). mysql.conf configuration values. See below for [nested schema](#spec.userConfig.mysql).
- [`mysql_incremental_backup`](#spec.userConfig.mysql_incremental_backup-property){: name='spec.userConfig.mysql_incremental_backup-property'} (object). MySQL incremental backup configuration. See below for [nested schema](#spec.userConfig.mysql_incremental_backup).
- [`mysql_version`](#spec.userConfig.mysql_version-property){: name='spec.userConfig.mysql_version-property'} (string). Available versions: `8`, `8.4`. Newer versions may also be available.
    MySQL major version. Deprecated values: `8`.
- [`private_access`](#spec.userConfig.private_access-property){: name='spec.userConfig.private_access-property'} (object). Allow access to selected service ports from private networks. See below for [nested schema](#spec.userConfig.private_access).
- [`privatelink_access`](#spec.userConfig.privatelink_access-property){: name='spec.userConfig.privatelink_access-property'} (object). Allow access to selected service components through Privatelink. See below for [nested schema](#spec.userConfig.privatelink_access).
- [`project_to_fork_from`](#spec.userConfig.project_to_fork_from-property){: name='spec.userConfig.project_to_fork_from-property'} (string, Immutable, Pattern: `^[a-z][-a-z0-9]{0,63}$|^$`, MaxLength: 63). Name of another project to fork a service from. This has effect only when a new service is being created.
- [`public_access`](#spec.userConfig.public_access-property){: name='spec.userConfig.public_access-property'} (object). Allow access to selected service ports from the public Internet. See below for [nested schema](#spec.userConfig.public_access).
- [`recovery_target_time`](#spec.userConfig.recovery_target_time-property){: name='spec.userConfig.recovery_target_time-property'} (string, Immutable, MaxLength: 32). Recovery target time when forking a service. This has effect only when a new service is being created.
- [`service_log`](#spec.userConfig.service_log-property){: name='spec.userConfig.service_log-property'} (boolean). Store logs for the service so that they are available in the HTTP API and console.
- [`service_to_fork_from`](#spec.userConfig.service_to_fork_from-property){: name='spec.userConfig.service_to_fork_from-property'} (string, Immutable, Pattern: `^[a-z][-a-z0-9]{0,63}$|^$`, MaxLength: 64). Name of another service to fork from. This has effect only when a new service is being created.
- [`static_ips`](#spec.userConfig.static_ips-property){: name='spec.userConfig.static_ips-property'} (boolean). Use static public IP addresses.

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
- [`dump_tool`](#spec.userConfig.migration.dump_tool-property){: name='spec.userConfig.migration.dump_tool-property'} (string, Enum: `mydumper`, `mysqldump`). Experimental! Tool to use for database dump and restore during migration. Default: mysqldump.
- [`ignore_dbs`](#spec.userConfig.migration.ignore_dbs-property){: name='spec.userConfig.migration.ignore_dbs-property'} (string, MaxLength: 2048). Comma-separated list of databases, which should be ignored during migration (supported by MySQL and PostgreSQL only at the moment).
- [`ignore_roles`](#spec.userConfig.migration.ignore_roles-property){: name='spec.userConfig.migration.ignore_roles-property'} (string, MaxLength: 2048). Comma-separated list of database roles, which should be ignored during migration (supported by PostgreSQL only at the moment).
- [`method`](#spec.userConfig.migration.method-property){: name='spec.userConfig.migration.method-property'} (string, Enum: `dump`, `replication`). The migration method to be used (currently supported only by Redis, MySQL and PostgreSQL service types).
- [`password`](#spec.userConfig.migration.password-property){: name='spec.userConfig.migration.password-property'} (string, MaxLength: 256). Password for authentication with the server where to migrate data from.
- [`reestablish_replication`](#spec.userConfig.migration.reestablish_replication-property){: name='spec.userConfig.migration.reestablish_replication-property'} (boolean). Skip dump-restore part and start replication.
- [`ssl`](#spec.userConfig.migration.ssl-property){: name='spec.userConfig.migration.ssl-property'} (boolean). The server where to migrate data from is secured with SSL.
- [`username`](#spec.userConfig.migration.username-property){: name='spec.userConfig.migration.username-property'} (string, MaxLength: 256). User name for authentication with the server where to migrate data from.

### mysql {: #spec.userConfig.mysql }

_Appears on [`spec.userConfig`](#spec.userConfig)._

mysql.conf configuration values.

**Optional**

- [`automatic_sp_privileges`](#spec.userConfig.mysql.automatic_sp_privileges-property){: name='spec.userConfig.mysql.automatic_sp_privileges-property'} (boolean). When enabled, the server automatically grants the EXECUTE and ALTER ROUTINE privileges to the creator of a stored routine and drops them when the routine is dropped.
- [`collation_server`](#spec.userConfig.mysql.collation_server-property){: name='spec.userConfig.mysql.collation_server-property'} (string, Enum: `utf8mb4_0900_ai_ci`, `utf8mb4_0900_as_ci`, `utf8mb4_0900_as_cs`, `utf8mb4_0900_bin`, `utf8mb4_bg_0900_ai_ci`, `utf8mb4_bg_0900_as_cs`, `utf8mb4_bin`, `utf8mb4_bs_0900_ai_ci`, `utf8mb4_bs_0900_as_cs`, `utf8mb4_croatian_ci`, `utf8mb4_cs_0900_ai_ci`, `utf8mb4_cs_0900_as_cs`, `utf8mb4_czech_ci`, `utf8mb4_da_0900_ai_ci`, `utf8mb4_da_0900_as_cs`, `utf8mb4_danish_ci`, `utf8mb4_de_pb_0900_ai_ci`, `utf8mb4_de_pb_0900_as_cs`, `utf8mb4_eo_0900_ai_ci`, `utf8mb4_eo_0900_as_cs`, `utf8mb4_es_0900_ai_ci`, `utf8mb4_es_0900_as_cs`, `utf8mb4_es_trad_0900_ai_ci`, `utf8mb4_es_trad_0900_as_cs`, `utf8mb4_esperanto_ci`, `utf8mb4_estonian_ci`, `utf8mb4_et_0900_ai_ci`, `utf8mb4_et_0900_as_cs`, `utf8mb4_general_ci`, `utf8mb4_german2_ci`, `utf8mb4_gl_0900_ai_ci`, `utf8mb4_gl_0900_as_cs`, `utf8mb4_hr_0900_ai_ci`, `utf8mb4_hr_0900_as_cs`, `utf8mb4_hu_0900_ai_ci`, `utf8mb4_hu_0900_as_cs`, `utf8mb4_hungarian_ci`, `utf8mb4_icelandic_ci`, `utf8mb4_is_0900_ai_ci`, `utf8mb4_is_0900_as_cs`, `utf8mb4_ja_0900_as_cs`, `utf8mb4_ja_0900_as_cs_ks`, `utf8mb4_la_0900_ai_ci`, `utf8mb4_la_0900_as_cs`, `utf8mb4_latvian_ci`, `utf8mb4_lithuanian_ci`, `utf8mb4_lt_0900_ai_ci`, `utf8mb4_lt_0900_as_cs`, `utf8mb4_lv_0900_ai_ci`, `utf8mb4_lv_0900_as_cs`, `utf8mb4_mn_cyrl_0900_ai_ci`, `utf8mb4_mn_cyrl_0900_as_cs`, `utf8mb4_nb_0900_ai_ci`, `utf8mb4_nb_0900_as_cs`, `utf8mb4_nn_0900_ai_ci`, `utf8mb4_nn_0900_as_cs`, `utf8mb4_persian_ci`, `utf8mb4_pl_0900_ai_ci`, `utf8mb4_pl_0900_as_cs`, `utf8mb4_polish_ci`, `utf8mb4_ro_0900_ai_ci`, `utf8mb4_ro_0900_as_cs`, `utf8mb4_roman_ci`, `utf8mb4_romanian_ci`, `utf8mb4_ru_0900_ai_ci`, `utf8mb4_ru_0900_as_cs`, `utf8mb4_sinhala_ci`, `utf8mb4_sk_0900_ai_ci`, `utf8mb4_sk_0900_as_cs`, `utf8mb4_sl_0900_ai_ci`, `utf8mb4_sl_0900_as_cs`, `utf8mb4_slovak_ci`, `utf8mb4_slovenian_ci`, `utf8mb4_spanish2_ci`, `utf8mb4_spanish_ci`, `utf8mb4_sr_latn_0900_ai_ci`, `utf8mb4_sr_latn_0900_as_cs`, `utf8mb4_sv_0900_ai_ci`, `utf8mb4_sv_0900_as_cs`, `utf8mb4_swedish_ci`, `utf8mb4_tr_0900_ai_ci`, `utf8mb4_tr_0900_as_cs`, `utf8mb4_turkish_ci`, `utf8mb4_unicode_520_ci`, `utf8mb4_unicode_ci`, `utf8mb4_vi_0900_ai_ci`, `utf8mb4_vi_0900_as_cs`, `utf8mb4_vietnamese_ci`, `utf8mb4_zh_0900_as_cs`). The default collation for databases created without one, which their new tables then inherit. Only collations of the utf8mb4 character set are accepted. Databases Aiven creates, defaultdb and those added through the API or Console, keep utf8mb4_0900_ai_ci. Changing it leaves existing databases as they are. A change applies to new connections at once. After the next server restart, for example at maintenance, an upgrade, a plan change or a node replacement, sessions reset with COM_RESET_CONNECTION also compare strings with this collation, which a change without a restart does not do. Every 0900 collation except utf8mb4_0900_ai_ci has an id above 255, so after that restart MySQL announces a wrong character set to connecting clients. Clients that take their character set from the server, such as PHP mysqli and PDO without a charset option and MySQL Connector/NET (MySql.Data) without CharSet, must then set utf8mb4 themselves. Default is utf8mb4_0900_ai_ci.
- [`connect_timeout`](#spec.userConfig.mysql.connect_timeout-property){: name='spec.userConfig.mysql.connect_timeout-property'} (integer, Minimum: 2, Maximum: 3600). The number of seconds that the mysqld server waits for a connect packet before responding with Bad handshake.
- [`default_time_zone`](#spec.userConfig.mysql.default_time_zone-property){: name='spec.userConfig.mysql.default_time_zone-property'} (string, Pattern: `^([-+][\d:]*|[\w/]*)$`, MinLength: 2, MaxLength: 100). Default server time zone as an offset from UTC (from -12:00 to +12:00), a time zone name, or `SYSTEM` to use the MySQL server default.
- [`div_precision_increment`](#spec.userConfig.mysql.div_precision_increment-property){: name='spec.userConfig.mysql.div_precision_increment-property'} (integer, Minimum: 0, Maximum: 30). Number of digits by which to increase the scale of the result of division operations performed with the / operator. Default is 4.
- [`end_markers_in_json`](#spec.userConfig.mysql.end_markers_in_json-property){: name='spec.userConfig.mysql.end_markers_in_json-property'} (boolean). Whether optimizer JSON output such as EXPLAIN FORMAT=JSON adds end markers that repeat a structure's key near its closing bracket, making large JSON structures easier to read.
- [`eq_range_index_dive_limit`](#spec.userConfig.mysql.eq_range_index_dive_limit-property){: name='spec.userConfig.mysql.eq_range_index_dive_limit-property'} (integer, Minimum: 0, Maximum: 4294967295). The number of equality ranges in a query at or above which the optimizer switches from index dives to index statistics when estimating the number of qualifying rows. 0 means always use index dives. Default is 200.
- [`event_scheduler`](#spec.userConfig.mysql.event_scheduler-property){: name='spec.userConfig.mysql.event_scheduler-property'} (string, Enum: `OFF`, `ON`). Whether the event scheduler runs the events created with CREATE EVENT. Set OFF to stop every event on the service without dropping it, and ON to start them again. A change applies at once, without a restart. Events take effect only on the primary node. After a failover, they are re-enabled on the new primary. Default is ON.
- [`group_concat_max_len`](#spec.userConfig.mysql.group_concat_max_len-property){: name='spec.userConfig.mysql.group_concat_max_len-property'} (integer, Minimum: 4). The maximum permitted result length in bytes for the GROUP_CONCAT() function.
- [`information_schema_stats_expiry`](#spec.userConfig.mysql.information_schema_stats_expiry-property){: name='spec.userConfig.mysql.information_schema_stats_expiry-property'} (integer, Minimum: 900, Maximum: 31536000). The time, in seconds, before cached statistics expire.
- [`innodb_adaptive_hash_index`](#spec.userConfig.mysql.innodb_adaptive_hash_index-property){: name='spec.userConfig.mysql.innodb_adaptive_hash_index-property'} (boolean). Whether InnoDB adaptive hash indexing is enabled. The optimal setting is workload-dependent: it speeds up lookups for some workloads but its internal latch can become a contention point under high concurrency, in which case disabling it can improve throughput.
- [`innodb_change_buffer_max_size`](#spec.userConfig.mysql.innodb_change_buffer_max_size-property){: name='spec.userConfig.mysql.innodb_change_buffer_max_size-property'} (integer, Minimum: 0, Maximum: 50). Maximum size for the InnoDB change buffer, as a percentage of the total size of the buffer pool. Default is 25.
- [`innodb_change_buffering`](#spec.userConfig.mysql.innodb_change_buffering-property){: name='spec.userConfig.mysql.innodb_change_buffering-property'} (string, Enum: `all`, `changes`, `deletes`, `inserts`, `none`, `purges`). Which changes to secondary indexes InnoDB buffers and applies later: none, inserts, deletes, changes, purges or all. Buffering speeds up bulk loads and write-heavy workloads on tables whose secondary indexes are larger than the buffer pool. Default is all on MySQL 8.0 and none on MySQL 8.4.
- [`innodb_flush_neighbors`](#spec.userConfig.mysql.innodb_flush_neighbors-property){: name='spec.userConfig.mysql.innodb_flush_neighbors-property'} (integer, Minimum: 0, Maximum: 2). Specifies whether flushing a page from the InnoDB buffer pool also flushes other dirty pages in the same extent (default is 1): 0 - dirty pages in the same extent are not flushed, 1 - flush contiguous dirty pages in the same extent, 2 - flush dirty pages in the same extent.
- [`innodb_ft_cache_size`](#spec.userConfig.mysql.innodb_ft_cache_size-property){: name='spec.userConfig.mysql.innodb_ft_cache_size-property'} (integer, Minimum: 1600000, Maximum: 80000000). The size in bytes of the InnoDB FULLTEXT index cache for each table. Pending index updates are flushed to disk when the cache reaches this limit. innodb_ft_total_cache_size controls the combined cache limit for all tables. Default is 8000000. Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_ft_enable_stopword`](#spec.userConfig.mysql.innodb_ft_enable_stopword-property){: name='spec.userConfig.mysql.innodb_ft_enable_stopword-property'} (boolean). Whether stopword processing is applied when creating or rebuilding an InnoDB FULLTEXT index. Enabled by default.
- [`innodb_ft_max_token_size`](#spec.userConfig.mysql.innodb_ft_max_token_size-property){: name='spec.userConfig.mysql.innodb_ft_max_token_size-property'} (integer, Minimum: 10, Maximum: 84). Maximum length of words that are stored in an InnoDB FULLTEXT index. Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_ft_min_token_size`](#spec.userConfig.mysql.innodb_ft_min_token_size-property){: name='spec.userConfig.mysql.innodb_ft_min_token_size-property'} (integer, Minimum: 0, Maximum: 16). Minimum length of words that are stored in an InnoDB FULLTEXT index. Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_ft_num_word_optimize`](#spec.userConfig.mysql.innodb_ft_num_word_optimize-property){: name='spec.userConfig.mysql.innodb_ft_num_word_optimize-property'} (integer, Minimum: 1000, Maximum: 10000). Number of words processed during each OPTIMIZE TABLE operation on an InnoDB FULLTEXT index. Default is 2000.
- [`innodb_ft_result_cache_limit`](#spec.userConfig.mysql.innodb_ft_result_cache_limit-property){: name='spec.userConfig.mysql.innodb_ft_result_cache_limit-property'} (integer, Minimum: 1000000, Maximum: 4294967295). Maximum memory in bytes used per query for the InnoDB FULLTEXT search query result cache. Aiven sizes this automatically based on the service plan's memory; setting a value overrides the calculated default.
- [`innodb_ft_server_stopword_table`](#spec.userConfig.mysql.innodb_ft_server_stopword_table-property){: name='spec.userConfig.mysql.innodb_ft_server_stopword_table-property'} (string, Pattern: `^.+/.+$`, MaxLength: 1024). This option is used to specify your own InnoDB FULLTEXT index stopword list for all InnoDB tables.
- [`innodb_ft_sort_pll_degree`](#spec.userConfig.mysql.innodb_ft_sort_pll_degree-property){: name='spec.userConfig.mysql.innodb_ft_sort_pll_degree-property'} (integer, Minimum: 1, Maximum: 32). The number of parallel threads used to tokenize and index text when building an InnoDB FULLTEXT index. Default is 2. Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_ft_total_cache_size`](#spec.userConfig.mysql.innodb_ft_total_cache_size-property){: name='spec.userConfig.mysql.innodb_ft_total_cache_size-property'} (integer, Minimum: 32000000, Maximum: 1600000000). The combined memory limit in bytes for InnoDB FULLTEXT index caches across all tables. When an index operation reaches this limit, InnoDB forces cached index updates to disk to reduce memory usage. Values above 5% of plan RAM are rejected. Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_ft_user_stopword_table`](#spec.userConfig.mysql.innodb_ft_user_stopword_table-property){: name='spec.userConfig.mysql.innodb_ft_user_stopword_table-property'} (string, Pattern: `^.+/.+$`, MaxLength: 1024). This option is used to specify your own InnoDB FULLTEXT index stopword list for specific InnoDB tables.
- [`innodb_io_capacity`](#spec.userConfig.mysql.innodb_io_capacity-property){: name='spec.userConfig.mysql.innodb_io_capacity-property'} (integer, Minimum: 100, Maximum: 4294967295). The number of I/O operations per second (IOPS) available to InnoDB background tasks, such as flushing pages from the buffer pool and merging data from the change buffer. Set this to a value appropriate for the underlying storage; it must not exceed innodb_io_capacity_max.
- [`innodb_io_capacity_max`](#spec.userConfig.mysql.innodb_io_capacity_max-property){: name='spec.userConfig.mysql.innodb_io_capacity_max-property'} (integer, Minimum: 100, Maximum: 4294967295). The maximum number of I/O operations per second (IOPS) that InnoDB background tasks may perform when flushing falls behind. Defaults to twice innodb_io_capacity (minimum 2000). This must be greater than or equal to innodb_io_capacity.
- [`innodb_lock_wait_timeout`](#spec.userConfig.mysql.innodb_lock_wait_timeout-property){: name='spec.userConfig.mysql.innodb_lock_wait_timeout-property'} (integer, Minimum: 1, Maximum: 3600). The length of time in seconds an InnoDB transaction waits for a row lock before giving up. Default is 120.
- [`innodb_log_buffer_size`](#spec.userConfig.mysql.innodb_log_buffer_size-property){: name='spec.userConfig.mysql.innodb_log_buffer_size-property'} (integer, Minimum: 1048576, Maximum: 4294967296). The size in bytes of the buffer that InnoDB uses to write to the log files on disk. Requests above 15% of the RAM provided by your service plan are rejected, because a larger buffer leaves less memory for the buffer pool and client connections.
- [`innodb_max_dirty_pages_pct`](#spec.userConfig.mysql.innodb_max_dirty_pages_pct-property){: name='spec.userConfig.mysql.innodb_max_dirty_pages_pct-property'} (number, Minimum: 5, Maximum: 99). Percentage of dirty pages in the InnoDB buffer pool at which InnoDB starts flushing aggressively. Lowering it spreads write I/O more evenly and shortens crash recovery, at the cost of flushing pages that might have been modified again. Must stay at or above innodb_max_dirty_pages_pct_lwm. Default is 90.
- [`innodb_max_dirty_pages_pct_lwm`](#spec.userConfig.mysql.innodb_max_dirty_pages_pct_lwm-property){: name='spec.userConfig.mysql.innodb_max_dirty_pages_pct_lwm-property'} (number, Minimum: 0, Maximum: 99). Percentage of dirty pages in the InnoDB buffer pool at which InnoDB starts pre-flushing, to keep the dirty page ratio from reaching innodb_max_dirty_pages_pct. 0 turns pre-flushing off. Cannot be set above innodb_max_dirty_pages_pct. Default is 10.
- [`innodb_max_purge_lag`](#spec.userConfig.mysql.innodb_max_purge_lag-property){: name='spec.userConfig.mysql.innodb_max_purge_lag-property'} (integer, Minimum: 0, Maximum: 4294967295). Number of outstanding transactions the InnoDB purge operation may fall behind by before INSERT, UPDATE and DELETE are delayed to let it catch up. The delay applies per row and grows with the lag, and it is capped by innodb_max_purge_lag_delay, which has to be set as well for this option to have any effect. Default is 0, which never delays anything.
- [`innodb_max_purge_lag_delay`](#spec.userConfig.mysql.innodb_max_purge_lag_delay-property){: name='spec.userConfig.mysql.innodb_max_purge_lag_delay-property'} (integer, Minimum: 0, Maximum: 10000000). Cap in microseconds on the per-row delay innodb_max_purge_lag applies to INSERT, UPDATE and DELETE. MySQL clamps the delay to this value unconditionally, so while this is 0 no delay is ever applied and innodb_max_purge_lag on its own does nothing. Both options must be non-zero for either to take effect. Default is 0.
- [`innodb_online_alter_log_max_size`](#spec.userConfig.mysql.innodb_online_alter_log_max_size-property){: name='spec.userConfig.mysql.innodb_online_alter_log_max_size-property'} (integer, Minimum: 65536, Maximum: 1099511627776). The upper limit in bytes on the size of the temporary log files used during online DDL operations for InnoDB tables.
- [`innodb_optimize_fulltext_only`](#spec.userConfig.mysql.innodb_optimize_fulltext_only-property){: name='spec.userConfig.mysql.innodb_optimize_fulltext_only-property'} (boolean). When enabled, OPTIMIZE TABLE on InnoDB tables only updates the FULLTEXT index instead of rebuilding the table. Intended to be enabled temporarily during FULLTEXT index maintenance and disabled afterwards; while enabled, OPTIMIZE TABLE does not reclaim table space.
- [`innodb_print_all_deadlocks`](#spec.userConfig.mysql.innodb_print_all_deadlocks-property){: name='spec.userConfig.mysql.innodb_print_all_deadlocks-property'} (boolean). When enabled, information about all deadlocks in InnoDB user transactions is recorded in the error log. Disabled by default.
- [`innodb_read_io_threads`](#spec.userConfig.mysql.innodb_read_io_threads-property){: name='spec.userConfig.mysql.innodb_read_io_threads-property'} (integer, Minimum: 1, Maximum: 64). The number of I/O threads for read operations in InnoDB. Default is 4. Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_rollback_on_timeout`](#spec.userConfig.mysql.innodb_rollback_on_timeout-property){: name='spec.userConfig.mysql.innodb_rollback_on_timeout-property'} (boolean). When enabled a transaction timeout causes InnoDB to abort and roll back the entire transaction. Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_sort_buffer_size`](#spec.userConfig.mysql.innodb_sort_buffer_size-property){: name='spec.userConfig.mysql.innodb_sort_buffer_size-property'} (integer, Minimum: 65536, Maximum: 67108864). The size in bytes of the sort buffer used when creating InnoDB indexes. Also controls the read and write buffer sizes for the temporary log used during online DDL operations. Default is 1048576 (1 MiB). Changing this parameter will lead to a restart of the MySQL service.
- [`innodb_thread_concurrency`](#spec.userConfig.mysql.innodb_thread_concurrency-property){: name='spec.userConfig.mysql.innodb_thread_concurrency-property'} (integer, Minimum: 0, Maximum: 1000). Defines the maximum number of threads permitted inside of InnoDB. Default is 0 (infinite concurrency - no limit).
- [`innodb_write_io_threads`](#spec.userConfig.mysql.innodb_write_io_threads-property){: name='spec.userConfig.mysql.innodb_write_io_threads-property'} (integer, Minimum: 1, Maximum: 64). The number of I/O threads for write operations in InnoDB. Default is 4. Changing this parameter will lead to a restart of the MySQL service.
- [`interactive_timeout`](#spec.userConfig.mysql.interactive_timeout-property){: name='spec.userConfig.mysql.interactive_timeout-property'} (integer, Minimum: 30, Maximum: 604800). The number of seconds the server waits for activity on an interactive connection before closing it.
- [`internal_tmp_mem_storage_engine`](#spec.userConfig.mysql.internal_tmp_mem_storage_engine-property){: name='spec.userConfig.mysql.internal_tmp_mem_storage_engine-property'} (string, Enum: `MEMORY`, `TempTable`). The storage engine for in-memory internal temporary tables.
- [`log_output`](#spec.userConfig.mysql.log_output-property){: name='spec.userConfig.mysql.log_output-property'} (string, Enum: `INSIGHTS`, `INSIGHTS,TABLE`, `NONE`, `TABLE`). The slow log output destination when slow_query_log is ON. To enable MySQL AI Insights, choose INSIGHTS. To use MySQL AI Insights and the mysql.slow_log table at the same time, choose INSIGHTS,TABLE. To only use the mysql.slow_log table, choose TABLE. To silence slow logs, choose NONE.
- [`long_query_time`](#spec.userConfig.mysql.long_query_time-property){: name='spec.userConfig.mysql.long_query_time-property'} (number, Minimum: 0, Maximum: 3600). The slow_query_logs work as SQL statements that take more than long_query_time seconds to execute. Requests to set this below 0.05 seconds are rejected. Lower values log almost every statement, which can fill the disk, and AI Insights ignores queries under 50 ms.
- [`lower_case_table_names`](#spec.userConfig.mysql.lower_case_table_names-property){: name='spec.userConfig.mysql.lower_case_table_names-property'} (integer, Enum: `0`, `1`, Immutable). Sets how table and database names are stored and compared. 0 = case-sensitive (default), 1 = names stored lowercase, comparisons are case-insensitive. This option can only be set when creating the service and cannot be changed later. See https://dev.mysql.com/doc/refman/8.0/en/identifier-case-sensitivity.html for details.
- [`max_allowed_packet`](#spec.userConfig.mysql.max_allowed_packet-property){: name='spec.userConfig.mysql.max_allowed_packet-property'} (integer, Minimum: 102400, Maximum: 1073741824). Size of the largest message in bytes that can be received by the server. Default is 67108864 (64M). Statements and rows larger than this are rejected with a packet too large error.
- [`max_connections`](#spec.userConfig.mysql.max_connections-property){: name='spec.userConfig.mysql.max_connections-property'} (integer, Minimum: 30, Maximum: 100000). The maximum permitted number of simultaneous client connections. Lower this to reserve memory for other work. The value cannot exceed the limit provided by your service plan. Upgrading the plan does not raise a value you have set explicitly, so increase it yourself after an upgrade.
- [`max_execution_time`](#spec.userConfig.mysql.max_execution_time-property){: name='spec.userConfig.mysql.max_execution_time-property'} (integer, Minimum: 0, Maximum: 4294967295). Execution timeout in milliseconds for read-only top-level SELECT statements. 0 (the default) means no timeout.
- [`max_heap_table_size`](#spec.userConfig.mysql.max_heap_table_size-property){: name='spec.userConfig.mysql.max_heap_table_size-property'} (integer, Minimum: 1048576, Maximum: 1073741824). Limits the size of internal in-memory tables. Also set tmp_table_size. Default is 16777216 (16M).
- [`max_seeks_for_key`](#spec.userConfig.mysql.max_seeks_for_key-property){: name='spec.userConfig.mysql.max_seeks_for_key-property'} (integer, Minimum: 1). Limit on the assumed maximum number of index seeks when looking up rows based on a key. Lowering this value causes the optimizer to prefer index lookups over table scans.
- [`max_user_connections`](#spec.userConfig.mysql.max_user_connections-property){: name='spec.userConfig.mysql.max_user_connections-property'} (integer, Minimum: 0, Maximum: 99990). The maximum number of simultaneous connections permitted to any single user account. 0, the default, means no per-account limit. Any other value must be at least 10 below max_connections, so that monitoring and your own admin sessions can still connect when an application saturates its own limit. Aiven's replication and management connections are unaffected however low you set this.
- [`net_buffer_length`](#spec.userConfig.mysql.net_buffer_length-property){: name='spec.userConfig.mysql.net_buffer_length-property'} (integer, Minimum: 1024, Maximum: 1048576). Start sizes of connection buffer and result buffer. Default is 16384 (16K). Changing this parameter will lead to a restart of the MySQL service.
- [`net_read_timeout`](#spec.userConfig.mysql.net_read_timeout-property){: name='spec.userConfig.mysql.net_read_timeout-property'} (integer, Minimum: 1, Maximum: 3600). The number of seconds to wait for more data from a connection before aborting the read.
- [`net_write_timeout`](#spec.userConfig.mysql.net_write_timeout-property){: name='spec.userConfig.mysql.net_write_timeout-property'} (integer, Minimum: 1, Maximum: 3600). The number of seconds to wait for a block to be written to a connection before aborting the write.
- [`optimizer_prune_level`](#spec.userConfig.mysql.optimizer_prune_level-property){: name='spec.userConfig.mysql.optimizer_prune_level-property'} (integer, Minimum: 0, Maximum: 1). Controls the heuristics applied during query optimization to prune less-promising partial plans from the optimizer search space. 0 disables heuristics (exhaustive search); 1 prunes plans based on the number of rows retrieved.
- [`optimizer_search_depth`](#spec.userConfig.mysql.optimizer_search_depth-property){: name='spec.userConfig.mysql.optimizer_search_depth-property'} (integer, Minimum: 0, Maximum: 62). Maximum depth of search performed by the query optimizer when choosing a join order. Larger values produce better plans for joins over many tables but take longer to compile; 0 lets the optimizer choose the depth automatically.
- [`optimizer_switch`](#spec.userConfig.mysql.optimizer_switch-property){: name='spec.userConfig.mysql.optimizer_switch-property'} (string). Comma-separated list of optimizer flag assignments in the form flag=on|off|default, or the single value `default` to reset all flags. Flags not listed keep their current values. Controls query optimizer behaviors such as index merge, hash join and semijoin strategies.
- [`performance_schema_events_statements_history_size`](#spec.userConfig.mysql.performance_schema_events_statements_history_size-property){: name='spec.userConfig.mysql.performance_schema_events_statements_history_size-property'} (integer, Minimum: 0, Maximum: 1024). The number of rows per thread in the events_statements_history table. Changing this parameter will lead to a restart of the MySQL service.
- [`relay_log_space_limit`](#spec.userConfig.mysql.relay_log_space_limit-property){: name='spec.userConfig.mysql.relay_log_space_limit-property'} (integer, Minimum: 134217728). The maximum amount of space in bytes to use for all relay logs while replicating from an external migration source. When the limit is reached, the replication I/O thread stops fetching relay log events until the SQL thread has caught up. Raise this to give a large migration a bigger relay-log budget; ensure the service disk is sized accordingly. The setting applies only on the node replicating from the external source; standby nodes always use the Aiven-managed default (the smaller of 5 GiB and 30% of the service disk), which is also used when this option is left unset. Changing this parameter will lead to a restart of the MySQL service.
- [`schema_definition_cache`](#spec.userConfig.mysql.schema_definition_cache-property){: name='spec.userConfig.mysql.schema_definition_cache-property'} (integer, Minimum: 256, Maximum: 524288). The number of schema definition objects the data dictionary object cache can hold. Raise it above the number of schemas on the service to keep their definitions in memory. Each cached definition uses a small amount of memory, and the cache never holds more than the service's own schemas, so a high value costs nothing extra on a service with few schemas. Default is 256.
- [`slow_query_log`](#spec.userConfig.mysql.slow_query_log-property){: name='spec.userConfig.mysql.slow_query_log-property'} (boolean). Slow query log enables capturing of slow queries. Setting slow_query_log to false also truncates the mysql.slow_log table.
- [`sort_buffer_size`](#spec.userConfig.mysql.sort_buffer_size-property){: name='spec.userConfig.mysql.sort_buffer_size-property'} (integer, Minimum: 32768, Maximum: 1073741824). Sort buffer size in bytes for ORDER BY optimization. Default is 262144 (256K). Requests above 2% of the RAM provided by your service plan are rejected, because the buffer is allocated per session and its cost multiplies with the connection count.
- [`sql_mode`](#spec.userConfig.mysql.sql_mode-property){: name='spec.userConfig.mysql.sql_mode-property'} (string, Pattern: `^[A-Z_]*(,[A-Z_]+)*$`, MaxLength: 1024). Global SQL mode. Set to empty to use MySQL server defaults. When creating a new service and not setting this field Aiven default SQL mode (strict, SQL standard compliant) will be assigned.
- [`sql_require_primary_key`](#spec.userConfig.mysql.sql_require_primary_key-property){: name='spec.userConfig.mysql.sql_require_primary_key-property'} (boolean). Require primary key to be defined for new tables or old tables modified with ALTER TABLE and fail if missing. It is recommended to always have primary keys because various functionality may break if any large table is missing them.
- [`tablespace_definition_cache`](#spec.userConfig.mysql.tablespace_definition_cache-property){: name='spec.userConfig.mysql.tablespace_definition_cache-property'} (integer, Minimum: 256, Maximum: 524288). The number of tablespace definition objects the data dictionary object cache can hold. Each InnoDB table stored in its own file is a separate tablespace, so raise it above the number of tables on the service to keep their tablespace definitions in memory. Each cached definition uses a small amount of memory, and the cache never holds more than the service's own tables, so a high value costs nothing extra on a service with few tables. Default is 256.
- [`tmp_table_size`](#spec.userConfig.mysql.tmp_table_size-property){: name='spec.userConfig.mysql.tmp_table_size-property'} (integer, Minimum: 1048576, Maximum: 1073741824). Limits the size of internal in-memory tables. Also set max_heap_table_size. Default is 16777216 (16M).
- [`wait_timeout`](#spec.userConfig.mysql.wait_timeout-property){: name='spec.userConfig.mysql.wait_timeout-property'} (integer, Minimum: 1, Maximum: 2147483). The number of seconds the server waits for activity on a noninteractive connection before closing it. Requests to set this below 30 are rejected, because a shorter timeout closes your own idle connections between statements.
- [`windowing_use_high_precision`](#spec.userConfig.mysql.windowing_use_high_precision-property){: name='spec.userConfig.mysql.windowing_use_high_precision-property'} (boolean). Whether window functions are computed to high precision. Disabling this trades exactness for speed in window function evaluation.

### mysql_incremental_backup {: #spec.userConfig.mysql_incremental_backup }

_Appears on [`spec.userConfig`](#spec.userConfig)._

MySQL incremental backup configuration.

**Required**

- [`enabled`](#spec.userConfig.mysql_incremental_backup.enabled-property){: name='spec.userConfig.mysql_incremental_backup.enabled-property'} (boolean). Enable periodic incremental backups. When enabled, full_backup_week_schedule must be set. Incremental backups only store changes since the last backup, making them faster and more storage-efficient than full backups. This is particularly useful for large databases where daily full backups would be too time-consuming or expensive.

**Optional**

- [`full_backup_week_schedule`](#spec.userConfig.mysql_incremental_backup.full_backup_week_schedule-property){: name='spec.userConfig.mysql_incremental_backup.full_backup_week_schedule-property'} (string, Pattern: `^[a-z]+(,[a-z]+)*$`). Comma-separated list of days of the week when full backups should be created. Valid values: mon, tue, wed, thu, fri, sat, sun.

### private_access {: #spec.userConfig.private_access }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Allow access to selected service ports from private networks.

**Optional**

- [`mysql`](#spec.userConfig.private_access.mysql-property){: name='spec.userConfig.private_access.mysql-property'} (boolean). Allow clients to connect to mysql with a DNS name that always resolves to the service's private IP addresses. Only available in certain network locations.
- [`mysqlx`](#spec.userConfig.private_access.mysqlx-property){: name='spec.userConfig.private_access.mysqlx-property'} (boolean). Allow clients to connect to mysqlx with a DNS name that always resolves to the service's private IP addresses. Only available in certain network locations.
- [`prometheus`](#spec.userConfig.private_access.prometheus-property){: name='spec.userConfig.private_access.prometheus-property'} (boolean). Allow clients to connect to prometheus with a DNS name that always resolves to the service's private IP addresses. Only available in certain network locations.

### privatelink_access {: #spec.userConfig.privatelink_access }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Allow access to selected service components through Privatelink.

**Optional**

- [`mysql`](#spec.userConfig.privatelink_access.mysql-property){: name='spec.userConfig.privatelink_access.mysql-property'} (boolean). Enable mysql.
- [`mysqlx`](#spec.userConfig.privatelink_access.mysqlx-property){: name='spec.userConfig.privatelink_access.mysqlx-property'} (boolean). Enable mysqlx.
- [`prometheus`](#spec.userConfig.privatelink_access.prometheus-property){: name='spec.userConfig.privatelink_access.prometheus-property'} (boolean). Enable prometheus.

### public_access {: #spec.userConfig.public_access }

_Appears on [`spec.userConfig`](#spec.userConfig)._

Allow access to selected service ports from the public Internet.

**Optional**

- [`mysql`](#spec.userConfig.public_access.mysql-property){: name='spec.userConfig.public_access.mysql-property'} (boolean). Allow clients to connect to mysql from the public internet for service nodes that are in a project VPC or another type of private network.
- [`mysqlx`](#spec.userConfig.public_access.mysqlx-property){: name='spec.userConfig.public_access.mysqlx-property'} (boolean). Allow clients to connect to mysqlx from the public internet for service nodes that are in a project VPC or another type of private network.
- [`prometheus`](#spec.userConfig.public_access.prometheus-property){: name='spec.userConfig.public_access.prometheus-property'} (boolean). Allow clients to connect to prometheus from the public internet for service nodes that are in a project VPC or another type of private network.
