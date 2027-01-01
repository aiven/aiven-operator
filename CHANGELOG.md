# Changelog

## [MAJOR.MINOR.PATCH] - YYYY-MM-DD

- Add `OpenSearch` field `userConfig.opensearch.ml_commons_connector_vertexai_enabled`, type `boolean`:
  Enable or disable the Vertex AI (google_cloud) connector for externally hosted models
- Add `Valkey` field `userConfig.valkey_forkless_save`, type `boolean`: Take RDB snapshots without the
  `fork` system call, avoiding the copy-on-write memory spike and the fork pause
- Upgrade to Go `1.27`, `sigs.k8s.io/controller-runtime` `v0.23.3` and the Kubernetes libraries `v0.35`
- Fix `KafkaTopic` reporting `409` "already exists" errors, Warning events and a temporary `Error` condition
  right after a topic is created, while Aiven does not list it yet
- Change `OpenSearch` field `userConfig.opensearch.node.search.cache.size`: pattern ~~`\d+(?:b|kb|mb|gb|tb)`~~
  → `[1-9]\d*(?:b|kb|mb|gb|tb|%)`

## v0.52.0 - 2026-12-23

- Fix `ConnectionPool` waiting forever for its database on PostgreSQL services with many databases,
  where the service response does not list every database
- Uninstalling the `aiven-operator-crds` Helm chart, or upgrading it to a version without a kind, now keeps the
  CRDs, so your resources and the Aiven resources they manage stay. Upgrade the chart to this version
  first: older versions still delete them. To remove the CRDs, delete them with `kubectl delete crd`
- `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`, `KafkaConnect`, `MySQL`, `Kafka` and `PostgreSQL` no longer take over an existing Aiven
  service of another type with the same name. The resource reports an `Error` condition naming both types and retries until
  the name is free, and deleting it leaves that service at Aiven untouched
- Fix `--development=false` being ignored: it now selects production logging defaults (JSON output,
  `info` level, stack traces on errors only). When both `--development` and `--zap-devel` are given, the
  last one on the command line wins
- Fix `ClickhouseGrant` leaving privileges in place when `spec` was changed shortly before a deletion, or
  after a failed update had granted part of them: deletion now revokes the last attempted grants as well
  as those in `spec`, and an update revokes the privileges a failed one granted. A grantee or role that
  no longer exists no longer stops the others from being revoked
- An update that fails with "not found" from Aiven now reports a Warning event and an `Error` condition and
  retries with backoff, instead of retrying every 10 seconds with no warning
- `MySQL`, `PostgreSQL`: a migration reported as `MigrationFailed` no longer turns into `MigrationComplete=True`
  once Aiven stops reporting it, so `deleteAfterMigration` no longer deletes its credentials Secret
- Fix `ServiceUser`, `ConnectionPool` and `ServiceUserRotation` publishing `<redacted>` passwords and Kafka
  access keys once Aiven stops returning service user secrets by default (from 1 March 2027). The operator
  now asks for them explicitly, so its Aiven token needs a role that can read service user credentials
- Add `Grafana` field `userConfig.auth_azuread.org_mapping`, type `array`: Map Azure AD groups to Grafana
  organizations and roles
- Add `Grafana` field `userConfig.auth_azuread.skip_org_role_sync`, type `boolean`: Stop automatically
  syncing user organizations and roles at sign-in
- Add `KafkaConnect` field `userConfig.kafka_connect_version`, type `string`: Available versions: `3.9`,
  `4.2`, `4.3`
- Add `Kafka` field `userConfig.kafka.sasl_oauthbearer_allow_unverified_audience`, type `boolean`: Accept
  tokens whatever their audience when sasl_oauthbearer_expected_audience is not set
- Add `Kafka` field `userConfig.kafka.sasl_oauthbearer_allow_unverified_issuer`, type `boolean`: Accept
  tokens whatever their issuer when sasl_oauthbearer_expected_issuer is not set
- Add `MySQL` field `userConfig.mysql.innodb_change_buffering`, type `string`: Which changes to secondary
  indexes InnoDB buffers and applies later: none, inserts, deletes, changes, purges or all
- Change `OpenSearch` field `userConfig.opensearch.cluster.filecache.remote_data_ratio`: minimum ~~`0`~~
  → `1`. If a resource sets it to `0`, change it to `1` or remove it, or edits to that resource can be rejected
- Add `PostgreSQL` field `userConfig.pg_cron`, type `object`: System-wide settings for the pg_cron extension
- Add `ServiceIntegrationEndpoint` field `rsyslog.octet_counted_framing`, type `boolean`: Frame each
  log message with its length prefix (RFC 6587 section 3.4.1) so multi-line records arrive whole at
  receivers that support it
- Add `Valkey` field `userConfig.valkey_hotkeys_sampling_percentage`, type `integer`: Percentage of key
  accesses sampled for hot key detection
- Add `Valkey` field `userConfig.valkey_hotkeys_top_k`, type `integer`: Number of hottest keys to track
  and report with the HOTKEYS GET command
- Add `Valkey` field `userConfig.valkey_hotkeys_window_seconds`, type `integer`: Length of the hot key
  reporting window in seconds. HOTKEYS GET reports the last completed window
- Add `Valkey` field `userConfig.valkey_modules_enabled`, type `array`: Modules loaded by the service

## v0.51.0 - 2026-11-20

- **BREAKING**: `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`, `KafkaConnect`, `MySQL`, `Kafka` and `PostgreSQL` now revert changes made outside Kubernetes. On every poll they restore
  `plan`, `cloudName`, `projectVpcId` or `projectVPCRef`, `maintenanceWindowDow`,
  `maintenanceWindowTime`, `terminationProtection`, `powered`, `disk_space`, `tags` and
  `technicalEmails` from the spec (`Clickhouse` does not restore `plan`), and recreates a service that was deleted at Aiven unless `powered` is `false`. A field left
  out of the spec is not compared, except `powered`, which defaults to `true`: a service powered off outside Kubernetes is
  powered on again. To
  keep settings managed in the Aiven Console, add the `controllers.aiven.io/management-policy: CreateOnly`
  annotation before upgrading
- **BREAKING**: `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`, `KafkaConnect`, `MySQL`, `Kafka` and `PostgreSQL` no longer clear the service's tags or technical emails when `tags` or
  `technicalEmails` is left out of the spec. Set `tags: {}` or `technicalEmails: []` to clear them,
  also in the first manifest of a new resource
- `pollInterval` (`--poll-interval`) now also applies to `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`,
  `KafkaConnect`, `MySQL`, `Kafka` and `PostgreSQL`: they re-reconcile against Aiven on that interval (default
  `10m`), not only when the spec changes
- Add `controllers.aiven.io/management-policy: CreateOnly` annotation, supported on `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`, `KafkaConnect`, `MySQL`, `Kafka` and `PostgreSQL`. The
  operator still creates a missing service and keeps its connection Secret in sync, but no longer
  applies spec changes or reverts changes made outside Kubernetes. Other kinds ignore it and emit a
  `ManagementPolicyNotSupported` warning event when the operator next applies their spec, such as on create or
  after a spec change
- `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`, `MySQL`, `Kafka`, `PostgreSQL`: `disk_space` on a service with an autoscaler integration is no longer an error. It is not
  applied, and a spec change emits a `DiskSpaceNotApplied` warning event
- `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`, `KafkaConnect`, `MySQL`, `Kafka`, `PostgreSQL`: a resource that sets both `projectVpcId` and `projectVPCRef` now reports an `Error`
  condition when polled while running or powered off, not only on its next update. Drop one of the two fields to clear it
- **BREAKING**: `Grafana`, `Valkey`, `Flink`, `OpenSearch`, `Clickhouse`, `KafkaConnect`, `MySQL`, `Kafka` and `PostgreSQL`: a
  `controllers.aiven.io/deletion-policy` value other than `Orphan` now blocks deletion with an `Error` condition, instead
  of deleting the service at Aiven. Remove the annotation to delete the service, or set it to `Orphan` to keep it
- `PostgreSQL`: a rejected `pg_version` upgrade check now reports why Aiven rejected it, instead of an
  empty result
- Add `ServiceUser` field `accessControl.valkeyAclDatabases`, type `array`: Database ids the user can access
- Change `Grafana` field `userConfig.dashboard_previews_enabled`: deprecated
- Change `Grafana` field `userConfig.dashboard_scenes_enabled`: deprecated
- Add `MySQL` field `userConfig.mysql.collation_server`, type `string`: The default collation for databases
  created without one, which their new tables then inherit
- Add `MySQL` field `userConfig.mysql.event_scheduler`, type `string`: Whether the event scheduler runs
  the events created with CREATE EVENT
- Add `MySQL` field `userConfig.mysql.innodb_ft_cache_size`, type `integer`: The size in bytes of the
  InnoDB FULLTEXT index cache for each table
- Add `MySQL` field `userConfig.mysql.innodb_ft_sort_pll_degree`, type `integer`: The number of parallel
  threads used to tokenize and index text when building an InnoDB FULLTEXT index
- Add `MySQL` field `userConfig.mysql.innodb_ft_total_cache_size`, type `integer`: The combined memory
  limit in bytes for InnoDB FULLTEXT index caches across all tables
- Add `MySQL` field `userConfig.mysql.innodb_sort_buffer_size`, type `integer`: The size in bytes of
  the sort buffer used when creating InnoDB indexes
- Add `MySQL` field `userConfig.mysql.schema_definition_cache`, type `integer`: The number of schema
  definition objects the data dictionary object cache can hold
- Add `MySQL` field `userConfig.mysql.tablespace_definition_cache`, type `integer`: The number of tablespace
  definition objects the data dictionary object cache can hold
- **BREAKING**: Change `MySQL` field `userConfig.binlog_retention_period`: maximum ~~`9007199254740991`~~ → `1814400`.
  A `MySQL` resource with a higher value is rejected on create or spec update; lower it to `1814400` or less before upgrading
- Add `OpenSearch` field `userConfig.opensearch.search_cancel_after_time_interval`, type `string`: Hard
  limit for search requests
- Add `OpenSearch` field `userConfig.opensearch.search_default_search_timeout`, type `string`: Soft timeout
  for search requests that don't set their own timeout
- Change `Valkey` field `userConfig.valkey_notify_keyspace_events`: pattern ~~`^[KEg\$lshzxentdmA]*$`~~
  → `^[KEg\$lshzxentdmpA]*$`

## v0.50.1 - 2026-11-12

- `Database` resources reconcile faster on services with many databases: up to 3 are reconciled at once, and
  checking an existing database usually takes one Aiven API call instead of paging through the service's databases

## v0.50.0 - 2026-11-05

- `ClickhouseUser` with `connInfoSecretSource` no longer fails every reconcile while the source Secret
  is missing: the source password is read only when it is applied at Aiven
- Add `Grafana` field `userConfig.metrics_disable_total_stats`, type `boolean`: Do not collect the grafana_stat_total_*
  and grafana_stat_totals_* metrics, which require periodic database queries
- `ServiceUser` no longer becomes `Running` with an empty password: it stays pending until Aiven returns
  the password or `connInfoSecretSource` assigns one, and reports an `Error` condition if that takes
  too long. A user that already exists at Aiven is adopted instead of failing with `409`

## v0.49.0 - 2026-10-26

- Setting both `projectVpcId` and `projectVPCRef` is now rejected when the resource is applied, also
  when webhooks are disabled. A resource that already sets both must drop one before its next update
- Change Go type of `BaseServiceFields.ProjectVPCID` from `string` to `*string` and the JSON tag of
  `Tags` and `TechnicalEmails` from `omitempty` to `omitzero`. CRD schema and manifests are
  unchanged; only Go code importing `api/v1alpha1` is affected
- Fix service webhooks refusing to delete a resource that sets both `projectVpcId` and `projectVPCRef`;
  the conflict is still rejected on create and update
- Add `Kafka` field `userConfig.kafka.group_consumer_heartbeat_interval_ms`, type `integer`: The heartbeat
  interval given to the members of a consumer group using the consumer rebalance protocol
- Add `Kafka` field `userConfig.kafka.group_consumer_max_heartbeat_interval_ms`, type `integer`: The
  maximum heartbeat interval allowed for consumer group members using the consumer rebalance protocol
- Add `Kafka` field `userConfig.kafka.group_consumer_max_session_timeout_ms`, type `integer`: The maximum
  session timeout allowed for consumer group members using the consumer rebalance protocol
- Add `Kafka` field `userConfig.kafka.group_consumer_min_heartbeat_interval_ms`, type `integer`: The
  minimum heartbeat interval allowed for consumer group members using the consumer rebalance protocol
- Add `Kafka` field `userConfig.kafka.group_consumer_min_session_timeout_ms`, type `integer`: The minimum
  session timeout allowed for consumer group members using the consumer rebalance protocol
- Add `Kafka` field `userConfig.kafka.group_consumer_session_timeout_ms`, type `integer`: The timeout
  used to detect consumer group member failures when using the consumer rebalance protocol
- Add `MySQL` field `userConfig.mysql.innodb_max_dirty_pages_pct_lwm`, type `number`: Percentage of dirty
  pages in the InnoDB buffer pool at which InnoDB starts pre-flushing, to keep the dirty page ratio
  from reaching innodb_max_dirty_pages_pct
- Add `MySQL` field `userConfig.mysql.innodb_max_dirty_pages_pct`, type `number`: Percentage of dirty
  pages in the InnoDB buffer pool at which InnoDB starts flushing aggressively
- Add `MySQL` field `userConfig.mysql.innodb_max_purge_lag_delay`, type `integer`: Cap in microseconds
  on the per-row delay innodb_max_purge_lag applies to INSERT, UPDATE and DELETE
- Add `MySQL` field `userConfig.mysql.innodb_max_purge_lag`, type `integer`: Number of outstanding transactions
  the InnoDB purge operation may fall behind by before INSERT, UPDATE and DELETE are delayed
  to let it catch up
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_max_model_on_node`, type `integer`: Maximum
  number of ML models that can be deployed on a single ML node. Defaults to 10
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_model_auto_deploy_enable`, type `boolean`:
  For externally hosted models only: automatically deploy a model on its first predict request instead
  of requiring an explicit deploy call first
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_model_auto_redeploy_enable`, type `boolean`:
  Automatically redeploy deployed or partially deployed models after ML nodes rejoin the cluster,
  e.g
- Change `PostgreSQL` field `userConfig.variant`: enum add `pg_lake`
- Add `ServiceIntegration` field `datadog.datadog_pg_dbname`, type `string`: Database the Datadog PostgreSQL
  check connects to
- Add `Valkey` field `userConfig.replicas`, type `integer`: Number of replicas per shard in the Valkey
  cluster. Only applies to cluster plans
- Add `Valkey` field `userConfig.shard_count`, type `integer`: Number of shards (primaries) in the Valkey
  cluster. Required for cluster plans
- Add `KafkaConnect` field `userConfig.custom_plugins`, type `array`: Install custom plugins uploaded
  via the custom file service
- Add `connInfoSecretRoute` (`dynamic`, `public`, `private`, `privatelink`) to `ServiceUser` and
  `ServiceUserRotation`. It selects the service endpoint published to the connection Secret as
  `HOST` and `PORT`; for Kafka also `SASL_HOST`/`SASL_PORT` and `SCHEMA_REGISTRY_HOST`/`SCHEMA_REGISTRY_PORT`.
  Set `privatelink` to publish the PrivateLink endpoint. Until the service exposes the chosen route,
  the Secret is left untouched and the resource reports an `Error` condition with reason
  `Preconditions`; a `ServiceUserRotation` also pauses rotation and runs as soon as the route appears.
  Leaving the field unset keeps the behavior of previous releases, so existing Secrets are not rewritten on upgrade.
- Fix `Reconciler error` ("the object has been modified") logged when a resource changed while the
  operator was writing its status. The conflict is now ignored and the state is recomputed by the next reconcile.
- Add `OpenSearch` field `userConfig.opensearch.knn_cache_item_expiry_enabled`, type `boolean`: Enable
  or disable removing KNN graphs from the cache when they are idle. Disabled by default
- Add `OpenSearch` field `userConfig.opensearch.knn_cache_item_expiry_minutes`, type `integer`: If enabled,
  the amount of time in minutes a KNN graph can be idle in the cache before being evicted
- Add `OpenSearch` field `userConfig.opensearch.knn_circuit_breaker_unset_percentage`, type `number`:
  The native memory usage, as a percentage below the KNN memory circuit breaker limit, at which a tripped
  circuit breaker resets
- Fix resources staying `ReadyToUse` after their connection secret failed to publish. The resource is
  now reported as not ready until the secret is published successfully.

## v0.48.0 - 2026-10-01

- **BREAKING**: `ServiceUser` now applies `spec.authentication` when creating Aiven users and
  corrects drift for existing users when the API returns this field. After upgrading, users whose
  authentication method differs from the spec will be updated during reconciliation. This can
  break connections from clients that don't support the configured method. Leaving the field
  unset keeps authentication unmanaged. The operator uses the password from `connInfoSecretSource`
  or reuses the current password from Aiven. If neither is available, reconciliation fails.
- Add `--controllers` flag and `controllers` Helm value to choose which kinds the operator reconciles,
  e.g. `Kafka,KafkaTopic` or `*,-Flink`.

## v0.47.0 - 2026-09-21

- Add up to 10% jitter to the periodic reconcile interval.
- Add kind: `ServiceUserRotation` to manage a rotating pool of service users behind a stable connection Secret.
- Change `Kafka` field `userConfig.karapace_version`: pattern ~~`^[0-9]+\.[0-9]+\.[0-9]+$`~~
- Remove the character pattern from `KafkaTopic` `tags` key and value; only the length limits remain.
- Add `Valkey` field `userConfig.valkey_active_defrag_ignore_bytes`, type `integer`: Minimum amount of
  fragmentation waste, in bytes, before active defragmentation starts
- Add `Valkey` field `userConfig.valkey_active_defrag_threshold_lower`, type `integer`: Minimum percentage
  of fragmentation before active defragmentation starts

## v0.46.0 - 2026-09-04

- Fix `KafkaSchema` silently ignoring the removal of `compatibilityLevel`: a subject-level override
  previously applied by the operator is now reverted to a snapshot of the registry's current global
  default. Overrides created outside the operator, or changed outside it since they were
  applied, are never modified.
  Resources whose `compatibilityLevel` was removed under an older operator version are not detected
  retroactively: their override is picked up again the next time `compatibilityLevel` is set and
  applied, after which removing the field reverts it as described above.
- Add `status.version` to service resources (`Kafka`, `PostgreSQL`, `MySQL`, `ClickHouse`, `OpenSearch`,
  `Grafana`, `Flink`, `Valkey`): the version the service is currently running.
- Deprecate `Project` in favor of `OrganizationProject`. `Project` keeps working; see the new
  [migration guide](https://aiven.github.io/aiven-operator/guides/migrate-project-to-organizationproject.html)
  for moving an existing project over without deleting it
- Change `Kafka` field `userConfig.schema_registry_config.sasl_oauthbearer_method_roles`: maxLength `4096`
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_connector_access_control_enabled`, type `boolean`:
  When set to true, the setting allows admins to control access and permissions to the connector
  API using backend_roles
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_trusted_connector_endpoints_regex`, type `array`:
  Adds the trusted endpoints to the cluster settings. Supports Java regex expressions
- Add `ServiceIntegration` field `datadog.datadog_function_metrics_enabled`, type `boolean`: Enable collection
  of PL/pgSQL function metrics from pg_stat_user_functions
- Add `ServiceIntegration` field `datadog.datadog_pg_relations`, type `array`: Relations to collect PostgreSQL
  relation metrics for, such as table size, index statistics, row counts, vacuum ages and
  locks

## v0.45.0 - 2026-08-24

- `ServiceUser`: increased the amount of concurrent reconcilers up to 10
- Fix `KafkaNativeACL` and `KafkaSchemaRegistryACL` to adopt the matching ACL that is already
  present on Aiven instead of trying to create a second one. Existence is decided by matching
  every identifying field against the ACL list. This
  covers an ACLs created outside the operator as well. Note
  that an adopted ACL is deleted together with the custom resource unless the
  `controllers.aiven.io/deletion-policy: Orphan` annotation is set.
- Fix `KafkaSchema` never converging when `schema` and `compatibilityLevel` change in the same apply:
  the compatibility level is now set before the new schema version is registered. Behavior change: a
  rejected schema leaves the new level applied, and tightening the level alongside a schema that violates it now fails.
- Docs: clarified that removing `KafkaSchema.spec.compatibilityLevel` leaves the existing
  subject-level override in place instead of reverting it to the registry's global default.
- Add `Kafka` field `userConfig.karapace_version`, type `string`: Pin a specific installed Karapace version
  on this service
- Add `Kafka` field `userConfig.schema_registry_config.sasl_oauthbearer_authentication_enabled`, type
  `boolean`: If enabled, the Schema Registry validates OAuth2/OIDC JWT bearer tokens on incoming requests
- Add `Kafka` field `userConfig.schema_registry_config.sasl_oauthbearer_authorization_enabled`, type
  `boolean`: If enabled, the Schema Registry enforces role-based authorization derived from the JWT
  roles claim
- Add `Kafka` field `userConfig.schema_registry_config.sasl_oauthbearer_method_roles`, type `object`:
  Mapping of HTTP methods to the list of roles allowed to perform them on the Schema Registry
- Add `Kafka` field `userConfig.schema_registry_config.sasl_oauthbearer_roles_claim_path`, type `string`:
  JSON path used to extract the roles claim from the JWT for Schema Registry authorization
- Add `MySQL` field `userConfig.mysql.max_connections`, type `integer`: The maximum permitted number
  of simultaneous client connections
- Add `MySQL` field `userConfig.mysql.max_user_connections`, type `integer`: The maximum number of simultaneous
  connections permitted to any single user account
- Add `PostgreSQL` field `userConfig.pg.pg_stat_plans.track`, type `string`: Controls which statements'
  plans are tracked
- Add `PostgreSQL` field `userConfig.pg_stat_plans_enable`, type `boolean`: Enable the pg_stat_plans
  extension. Changing this parameter causes a service restart
- Add `PostgreSQL` field `userConfig.pgbouncer.server_connect_timeout`, type `number`: If connection
  and login don’t finish in this amount of time, the connection will be closed
- Add `PostgreSQL` field `userConfig.pgbouncer.server_login_retry`, type `number`: If login to the server
  failed, because of failure to connect or from authentication, the pooler waits this much before
  retrying to connect
- Add `--poll-interval` flag and matching `pollInterval` Helm value, to configure how often
  resources in a steady state are re-reconciled against the Aiven API. Accepted range is 10m-60m,
  so the interval can only be raised; the default is unchanged at 10 minutes. Does not apply to
  the service kinds (`Clickhouse`, `Flink`, `Grafana`, `Kafka`, `KafkaConnect`, `MySQL`,
  `OpenSearch`, `PostgreSQL`, `Valkey`), which do not re-reconcile on a fixed interval.

## v0.44.0 - 2026-08-11

- Add kind: `OrganizationProject` to manage Aiven projects that belong to an organization or organizational unit.
- Fix `KafkaACL`, `KafkaQuota`, and `KafkaSchemaRegistryACL` to reach the `ReadyToUse`
  state in a single reconcile cycle after creation or update.
- Add `extraEnvs` option to Helm chart, to set additional environment variables on the operator deployment.
- Add `logging.encoder` option to Helm chart, to log in `json` or `console` format.
- Add `Valkey` field `userConfig.valkey_activedefrag`, type `boolean`: Enable active memory defragmentation
- Fix `ProjectVPC` adopting a VPC that Aiven is already tearing down. Re-creating a `ProjectVPC` with the
  same `cloudName` and `networkCidr` shortly after deleting one left the resource waiting forever for an
  `ACTIVE` state. It now waits for the old VPC to disappear and then creates a replacement.

## v0.43.0 - 2026-07-24

- Add `ServiceUser` field `username`, type `string`: Username of the service user on Aiven.
  Defaults to the resource name. Aiven accepts usernames that are **not** valid Kubernetes object names
  (e.g. containing underscores or uppercase characters); set this field to manage such users.
  Can only be set at creation and is immutable afterwards.
- Add `Grafana` field `userConfig.grafana_version`, type `string`: Available versions: `11`. Newer versions
  may also be available.
Grafana major version
- Add `KafkaConnect` field `userConfig.preferred_zones`, type `array`: List of preferred zone IDs for
  service node placement
- Add `MySQL` field `userConfig.mysql.automatic_sp_privileges`, type `boolean`: When enabled, the server
  automatically grants the EXECUTE and ALTER ROUTINE privileges to the creator of a stored routine
  and drops them when the routine is dropped
- Add `MySQL` field `userConfig.mysql.end_markers_in_json`, type `boolean`: Whether optimizer JSON output
  such as EXPLAIN FORMAT=JSON adds end markers that repeat a structure's key near its closing bracket,
  making large JSON structures easier to read
- Add `MySQL` field `userConfig.mysql.innodb_optimize_fulltext_only`, type `boolean`: When enabled, OPTIMIZE
  TABLE on InnoDB tables only updates the FULLTEXT index instead of rebuilding the table
- Add `MySQL` field `userConfig.mysql.windowing_use_high_precision`, type `boolean`: Whether window functions
  are computed to high precision
- Add `MySQL` field `userConfig.mysql.div_precision_increment`, type `integer`: Number of digits by which
  to increase the scale of the result of division operations performed with the / operator
- Add `MySQL` field `userConfig.mysql.eq_range_index_dive_limit`, type `integer`: The number of equality
  ranges in a query at or above which the optimizer switches from index dives to index statistics
  when estimating the number of qualifying rows
- Add `MySQL` field `userConfig.mysql.innodb_ft_enable_stopword`, type `boolean`: Whether stopword processing
  is applied when creating or rebuilding an InnoDB FULLTEXT index
- Add `MySQL` field `userConfig.mysql.innodb_ft_max_token_size`, type `integer`: Maximum length of words
  that are stored in an InnoDB FULLTEXT index
- Add `MySQL` field `userConfig.mysql.innodb_ft_num_word_optimize`, type `integer`: Number of words processed
  during each OPTIMIZE TABLE operation on an InnoDB FULLTEXT index
- Add `MySQL` field `userConfig.mysql.innodb_ft_result_cache_limit`, type `integer`: Maximum memory in
  bytes used per query for the InnoDB FULLTEXT search query result cache
- Add `MySQL` field `userConfig.mysql.innodb_ft_user_stopword_table`, type `string`: This option is used
  to specify your own InnoDB FULLTEXT index stopword list for specific InnoDB tables
- Add `MySQL` field `userConfig.mysql.max_execution_time`, type `integer`: Execution timeout in milliseconds
  for read-only top-level SELECT statements
- Add `MySQL` field `userConfig.mysql.max_seeks_for_key`, type `integer`: Limit on the assumed maximum
  number of index seeks when looking up rows based on a key
- Add `MySQL` field `userConfig.mysql.optimizer_prune_level`, type `integer`: Controls the heuristics
  applied during query optimization to prune less-promising partial plans from the optimizer search
  space
- Add `MySQL` field `userConfig.mysql.optimizer_search_depth`, type `integer`: Maximum depth of search
  performed by the query optimizer when choosing a join order
- Add `MySQL` field `userConfig.mysql.optimizer_switch`, type `string`: Comma-separated list of optimizer
  flag assignments in the form flag=on|off|default, or the single value 'default' to reset all
  flags
- Change `OpenSearch` field `userConfig.opensearch.http_max_content_length`: minimum ~~`1`~~ → `1048576`

## v0.42.0 - 2026-07-08

- Upgrade `sigs.k8s.io/controller-runtime` to `v0.21.0`; the minimum supported Kubernetes version is now `1.30`
- Add `Kafka` field `userConfig.preferred_zones`, type `array`: List of preferred zone IDs for service
  node placement
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.consumer_fetch_max_wait_ms`, type
  `integer`: The maximum amount of time the server will block before answering the fetch request if
  there isn't sufficient data to immediately satisfy `consumer_fetch_min_bytes`

## v0.41.0 - 2026-07-02

- Fix a stale `Error` status condition on resources after they recover
  from a failed reconciliation; the condition is now cleared once reconciliation succeeds
- Change `ClickhouseGrant` reconciliation to the managed reconciler: the resource now registers a
  finalizer, periodically re-reconciles, and reports `Running` status conditions
- Add Kafka SASL and Schema Registry endpoint keys to `ServiceUser` connection secrets for Kafka services.
- Change `ServiceIntegrationEndpoint` reconciliation to the managed reconciler: the resource now adopts a
  pre-existing endpoint matching its `endpointName` and `endpointType`.
- Change `ServiceIntegrationEndpoint` field `datadog.site`: enum add `us2.ddog-gov.com`
- Add new 'KafkaQuota' resource to manage quotas for Aiven for Apache Kafka® services.
- Change `ClickhouseDatabase` reconciliation to the managed reconciler: the resource now registers a
  finalizer, periodically re-reconciles, and reports `Running` status conditions
- Change `KafkaSchemaRegistryACL` reconciliation to the managed reconciler: the resource now registers a
  finalizer, periodically re-reconciles, and reports `Running` status conditions
- `ConnectionPool` reconciliation: changes to `poolMode` and `poolSize` are now detected and applied on
  update, and the connection info secret is kept in sync on every reconcile
- Add `Kafka` field `userConfig.kafka.group_coordinator_rebalance_protocols`, type `string`: The enabled
  consumer group rebalance protocols
- Add `Kafka` field `userConfig.kafka.group_share_delivery_count_limit`, type `integer`: The maximum
  delivery attempts for a share-group record
- Add `Kafka` field `userConfig.kafka.group_share_heartbeat_interval_ms`, type `integer`: The heartbeat
  interval used by share group members
- Add `Kafka` field `userConfig.kafka.group_share_max_groups`, type `integer`: The maximum number of
  share groups allowed on the broker
- Add `Kafka` field `userConfig.kafka.group_share_max_heartbeat_interval_ms`, type `integer`: The maximum
  heartbeat interval allowed for share group members
- Add `Kafka` field `userConfig.kafka.group_share_max_record_lock_duration_ms`, type `integer`: The maximum
  record lock duration allowed for share groups
- Add `Kafka` field `userConfig.kafka.group_share_max_session_timeout_ms`, type `integer`: The maximum
  session timeout allowed for share group members
- Add `Kafka` field `userConfig.kafka.group_share_max_size`, type `integer`: The maximum number of members
  allowed in a share group
- Add `Kafka` field `userConfig.kafka.group_share_min_heartbeat_interval_ms`, type `integer`: The minimum
  heartbeat interval allowed for share group members
- Add `Kafka` field `userConfig.kafka.group_share_min_record_lock_duration_ms`, type `integer`: The minimum
  record lock duration allowed for share groups
- Add `Kafka` field `userConfig.kafka.group_share_min_session_timeout_ms`, type `integer`: The minimum
  session timeout allowed for share group members
- Add `Kafka` field `userConfig.kafka.group_share_partition_max_record_locks`, type `integer`: The maximum
  number of record locks allowed per share group partition
- Add `Kafka` field `userConfig.kafka.group_share_record_lock_duration_ms`, type `integer`: The duration
  for which a fetched share-group record is locked
- Add `Kafka` field `userConfig.kafka.group_share_session_timeout_ms`, type `integer`: The timeout used
  to detect share group member failures
- Add `MySQL` field `userConfig.mysql.relay_log_space_limit`, type `integer`: The maximum amount of space
  in bytes to use for all relay logs while replicating from an external migration source
- Add `Kafka` field `userConfig.kafka.audit_log`, type `object`: Enable Kafka audit logging by providing
  this object. Removing it disables the feature
- Add `MySQL` field `userConfig.mysql.innodb_adaptive_hash_index`, type `boolean`: Whether InnoDB adaptive
  hash indexing is enabled
- Add `MySQL` field `userConfig.mysql.innodb_io_capacity_max`, type `integer`: The maximum number of
  I/O operations per second (IOPS) that InnoDB background tasks may perform when flushing falls behind
- Add `MySQL` field `userConfig.mysql.innodb_io_capacity`, type `integer`: The number of I/O operations
  per second (IOPS) available to InnoDB background tasks, such as flushing pages from the buffer
  pool and merging data from the change buffer
- Add `OpenSearch` field `userConfig.azure_migration.max_restore_bytes_per_sec`, type `string`: Throttles
  the restore rate per node. Defaults to unlimited
- Add `OpenSearch` field `userConfig.azure_migration.max_snapshot_bytes_per_sec`, type `string`: Throttles
  the snapshot rate per node. Defaults to 40mb
- Add `OpenSearch` field `userConfig.gcs_migration.max_restore_bytes_per_sec`, type `string`: Throttles
  the restore rate per node. Defaults to unlimited
- Add `OpenSearch` field `userConfig.gcs_migration.max_snapshot_bytes_per_sec`, type `string`: Throttles
  the snapshot rate per node. Defaults to 40mb
- Add `OpenSearch` field `userConfig.s3_migration.max_restore_bytes_per_sec`, type `string`: Throttles
  the restore rate per node. Defaults to unlimited
- Add `OpenSearch` field `userConfig.s3_migration.max_snapshot_bytes_per_sec`, type `string`: Throttles
  the snapshot rate per node. Defaults to 40mb
- Add `ServiceIntegrationEndpoint` field `rsyslog.escape_newlines`, type `boolean`: When true, embedded
  newlines in a log message are escaped so a multi-line record (e.g
- Change `ServiceIntegrationEndpoint` field `datadog.kafka_consumer_stats_timeout`: maximum ~~`300`~~
  → `298`
- Add `Kafka` field `userConfig.kafka_diskless.auto_diskless_topic_regexes`, type `array`: The regexes
  of topics to auto enable diskless
- Change `Kafka` field `userConfig.kafka.audit_log.aggregation_period_sec`: maximum ~~`600`~~ → `1800`

## v0.40.0 - 2026-06-05

- Add `MySQL` field `userConfig.mysql.performance_schema_events_statements_history_size`, type `integer`:
  The number of rows per thread in the events_statements_history table
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.consumer_fetch_max_bytes`, type
  `integer`: The maximum amount of data the server should return for a fetch request
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.consumer_max_partition_fetch_bytes`,
  type `integer`: The maximum amount of data per partition the server will return
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.consumer_receive_buffer_bytes`,
  type `integer`: The size of the TCP receive buffer (SO_RCVBUF) to use when reading data. -1 uses the
  OS default
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.consumer_request_timeout_ms`, type
  `integer`: The maximum time the client will wait for a response to a request
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.producer_request_timeout_ms`, type
  `integer`: The maximum time the client will wait for a response to a request
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.producer_send_buffer_bytes`, type
  `integer`: The size of the TCP send buffer (SO_SNDBUF) to use when sending data. -1 uses the OS
  default
- Add `UpgradePipelineStep` to manage [Aiven upgrade pipeline steps](https://aiven.io/docs/platform/howto/controlled-upgrade)

## v0.39.0 - 2026-05-29

- Add `KafkaSchema` field `references[].kafkaSchemaRef`, type `object`: Reference to another
  `KafkaSchema` resource in the same namespace. The subject and version are resolved from the
  referenced resource's spec and status, dependents pick up new versions automatically.
  Mutually exclusive with `subject` + `version` on the same entry.
- Change `KafkaSchema` field `references`: maxItems `100`
- **BREAKING**: Change `KafkaSchema` deletion to perform a hard delete instead of soft delete only.
  The subject is no longer visible in the registry's listing after deletion,
  and re-applying a `KafkaSchema` with the same `subjectName` after deletion starts at version 1.

## v0.38.0 - 2026-05-18

- Add `MySQL` and `PostgreSQL` field `migrationSecretSource`, type `object`: Reference to a Secret containing migration
  credentials. Secret keys must match userConfig.migration JSON field names. If set, takes precedence over userConfig.migration.
- Add `Clickhouse` field `userConfig.server_settings`, type `object`: ClickHouse server settings, which
  can be found in the `system.server_settings` table
- Add `Clickhouse` field `userConfig.session_settings`, type `object`: ClickHouse session settings, which
  can be found in the `system.settings` table
- Add `KafkaConnect` field `userConfig.kafka_connect.prefer_ipv6_address_enable`, type `boolean`: When
  enabled, connectors will automatically resolve IPv6 addresses from external server names configured
  with dual-stack
- Add `Kafka` field `userConfig.inkless`, type `object`: Inkless configuration values
- Add `Kafka` field `userConfig.kafka_connect_config.prefer_ipv6_address_enable`, type `boolean`: When
  enabled, connectors will automatically resolve IPv6 addresses from external server names configured
  with dual-stack
- Change `Kafka` field `userConfig.backup_interval_hours`: enum add `12`, `24`, `3`, `4`, `6`, `8`
- Add `MySQL` field `userConfig.mysql.lower_case_table_names`, type `integer`: Sets how table and database
  names are stored and compared
- Change `OpenSearch` field `userConfig.opensearch.cluster_max_shards_per_node`: minimum ~~`100`~~ → `10`
- Add `PostgreSQL` field `userConfig.pg.synchronous_commit`, type `string`: Sets the current transaction's
  synchronization level. The default is `off`
- Add `PostgreSQL` field `userConfig.switchover_windows`, type `array`: no description
- Change `PostgreSQL` field `userConfig.backup_interval_hours`: enum add `12`, `24`, `3`, `4`, `6`, `8`
- Add `ServiceIntegration` field `metrics.source_mysql.telegraf.gather_replica_status`, type `boolean`:
  Gather metrics from SHOW REPLICA STATUS command output
- Add `Valkey` field `userConfig.valkey_version`, type `string`: Available versions: `8.1`, `9.0`. Newer
  versions may also be available.
Valkey major version
- Add `KafkaSchema` field `references`, type `array`: Schema references for Protobuf or JSON schemas
  that import other schemas
- **BREAKING**: Remove deprecated `AlloyDBOmni` and `Cassandra` kinds and controllers from the operator
- **BREAKING**: Change `ServiceIntegration` field `integrationType`: enum remove `m3aggregator`, `m3coordinator`
- Add `MySQL` and `PostgreSQL` field `migrationSecretSource.deleteAfterMigration`, type `boolean`: When
  true, the operator deletes the referenced Secret after migration completes successfully. Defaults to `false`.
- Remove the 63-character limit for the `KafkaSchema` field `subjectName`
- Make `ConnectionPool` fields `databaseName` and `username` immutable
- Add `Clickhouse` field `userConfig.private_access.clickhouse_arrowflight`, type `boolean`: Allow clients
  to connect to clickhouse_arrowflight with a DNS name that always resolves to the service's private
  IP addresses
- Add `Clickhouse` field `userConfig.privatelink_access.clickhouse_arrowflight`, type `boolean`: Enable
  clickhouse_arrowflight
- Add `Clickhouse` field `userConfig.public_access.clickhouse_arrowflight`, type `boolean`: Allow clients
  to connect to clickhouse_arrowflight from the public internet for service nodes that are in a
  project VPC or another type of private network
- Add kind: `KafkaQuota`

## v0.37.0 - 2026-04-09

- Add `ServiceUser` field `accessControl`, type `object`: AccessControl configures service-specific access control rules for the user.
When this block is present, the operator manages the full access-control scope it contains
- Add `OpenSearchACLConfig` to manage OpenSearch ACL
- **BREAKING**: Removed `ClickhouseUser`/`ServiceUser` field `connInfoSecretSource.namespace`, type `string`: cross-namespace
  secret references are no longer supported. The source secret must be in the same namespace as the resource.
  This fixes a potential confused deputy vulnerability where the operator could be exploited to exfiltrate secrets from other namespaces.

## v0.36.0 - 2026-03-05

- `KafkaTopic`: continuous reconciliation now automatically re-creates topics that are deleted directly in Aiven (outside Kubernetes).
- Add `ServiceIntegration` field `destinationEndpointRef`, type `object`: Destination endpoint reference for the integration (if any).
- Fix service resources: resolve deadlock when deleting a service whose `terminationProtection` was set to `false` shortly before deletion
- Add `Clickhouse` field `userConfig.clickhouse_version`, type `string`: Available versions: `25.3`.
  Newer versions may also be available.
ClickHouse major version
- Add `Clickhouse` field `userConfig.tiered_storage_move_factor`, type `number`: The percentage of free
  disk space required on local storage before data is moved to object storage
- Change `Grafana` field `userConfig.smtp_server.from_address`: maxLength ~~`319`~~ → `254`, pattern
  ~~`^[A-Za-z0-9_\-\.+\'&]+@(([\da-zA-Z])([_\w-]{,62})\.){,127}(([\da-zA-Z])[_\w-]{,61})?([\da-zA-Z]\.((xn\-\-[a-zA-Z\d]+)|([a-zA-Z\d]{2,})))$`~~
- Add `KafkaConnect` field `userConfig.gcp_auth_allowed_urls`, type `array`: Allow-list of HTTPS URLs
  used to validate GCP credential_source requests for Kafka Connect
- Add `Kafka` field `userConfig.enable_ipv6`, type `boolean`: Register AAAA DNS records for the service,
  and allow IPv6 packets to service ports
- Add `Kafka` field `userConfig.gcp_auth_allowed_urls`, type `array`: Allow-list of HTTPS URLs used to
  validate GCP credential_source requests for Kafka Connect
- Add `OpenSearch` field `userConfig.opensearch_dashboards.session_keepalive`, type `boolean`: Determines
  whether the session TTL resets (is “kept alive”) on each user activity. Optional
- Add `OpenSearch` field `userConfig.opensearch_dashboards.session_ttl`, type `string`: Defines the time-to-live
  (TTL) for user sessions. The value should be a time value with unit, e.g
- Change `OpenSearch` field `userConfig.opensearch.cluster.remote_store.state.global_metadata.upload_timeout`:
  pattern ~~`\d+(?:d|h|m|s|ms|micros|nanos)`~~ → `^\d+\s*(?:[dhms]|ms|micros|nanos)$`
- Change `OpenSearch` field `userConfig.opensearch.cluster.remote_store.state.metadata_manifest.upload_timeout`:
  pattern ~~`\d+(?:d|h|m|s|ms|micros|nanos)`~~ → `^\d+\s*(?:[dhms]|ms|micros|nanos)$`
- Change `OpenSearch` field `userConfig.opensearch.cluster.remote_store.translog.buffer_interval`: pattern
  ~~`\d+(?:d|h|m|s|ms|micros|nanos)`~~ → `^\d+\s*(?:[dhms]|ms|micros|nanos)$`
- Change `OpenSearch` field `userConfig.opensearch.search.insights.top_queries.cpu.window_size`: pattern
  ~~`^(\*?[a-z0-9._-]*\*?|-\*?[a-z0-9._-]*\*?)(,(\*?[a-z0-9._-]*\*?|-\*?[a-z0-9._-]*\*?))*[,]?$`~~
  → `^\d+\s*(?:[dhms]|ms|micros|nanos)$`
- Change `OpenSearch` field `userConfig.opensearch.search.insights.top_queries.latency.window_size`:
  pattern ~~`^(\*?[a-z0-9._-]*\*?|-\*?[a-z0-9._-]*\*?)(,(\*?[a-z0-9._-]*\*?|-\*?[a-z0-9._-]*\*?))*[,]?$`~~
  → `^\d+\s*(?:[dhms]|ms|micros|nanos)$`
- Change `OpenSearch` field `userConfig.opensearch.search.insights.top_queries.memory.window_size`: pattern
  ~~`^(\*?[a-z0-9._-]*\*?|-\*?[a-z0-9._-]*\*?)(,(\*?[a-z0-9._-]*\*?|-\*?[a-z0-9._-]*\*?))*[,]?$`~~
  → `^\d+\s*(?:[dhms]|ms|micros|nanos)$`
- Change `ServiceIntegrationEndpoint` field `datadog.site`: enum add `ap2.datadoghq.com`
- Change `Valkey` field `userConfig.valkey_pubsub_client_output_buffer_limit`: maximum ~~`512`~~ → `262144`

## v0.35.0 - 2026-01-20

- **Upgraded controller-runtime to v0.16.6**: This version supports Kubernetes v0.28 and requires Go 1.20+. See [compatibility matrix](https://github.com/kubernetes-sigs/controller-runtime?tab=readme-ov-file#compatibility) for details.
- Change `MySQL` field `userConfig.binlog_retention_period`: maximum ~~`604800`~~ → `9007199254740991`
- Add `MySQL` field `userConfig.migration.dump_tool`, type `string`: Experimental! Tool to use for database
  dump and restore during migration. Default: mysqldump
- Remove `Redis` kind and controller from the operator: use `Valkey` instead for caching services, since Redis has reached end of life (EOL)
- Add `KafkaConnect` field `userConfig.sasl_oauthbearer_allowed_urls`, type `array`: List of allowed
  URLs for SASL OAUTHBEARER authentication
- Add `Kafka` field `userConfig.letsencrypt_sasl`, type `boolean`: Use a Let's Encrypt certificate authority
  (CA) for Kafka SASL authentication. (Default: False)
- Add `Kafka` field `userConfig.sasl_oauthbearer_allowed_urls`, type `array`: List of allowed URLs for
  SASL OAUTHBEARER authentication
- Add `PostgreSQL` field `userConfig.enable_ha_replica_dns`, type `boolean`: Creates a dedicated read-only
  DNS that automatically falls back to the primary if standby nodes are unavailable
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_model_access_control_enabled`, type `boolean`:
  Enable or disable model access control for ML Commons
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_native_memory_threshold`, type `integer`:
  Native memory threshold percentage for ML Commons
- Add `OpenSearch` field `userConfig.opensearch.ml_commons_only_run_on_ml_node`, type `boolean`: Enable
  or disable running ML Commons tasks only on ML nodes
- Add `MySQL` field `userConfig.migration.reestablish_replication`, type `boolean`: Skip dump-restore
  part and start replication
- Change `Valkey` field `userConfig.valkey_io_threads`: maximum ~~`32`~~ → `256`
- Add `Kafka` field `userConfig.backup_interval_hours`, type `integer`: Interval in hours between automatic
  backups. Minimum value is 3 hours
- Add `Kafka` field `userConfig.backup_retention_days`, type `integer`: Number of days to retain automatic
  backups
- Change `Kafka` field `userConfig.kafka_diskless.enabled`: immutable ~~`true`~~
- Add `PostgreSQL` field `userConfig.backup_interval_hours`, type `integer`: Interval in hours between
  automatic backups. Minimum value is 3 hours
- Add `PostgreSQL` field `userConfig.backup_retention_days`, type `integer`: Number of days to retain
  automatic backups

## v0.34.0 - 2025-10-21

- Change service version fields: removed enum validation from `userConfig`
  (affects `AlloyDBOmni.userConfig.alloydbomni_version`, `AlloyDBOmni.userConfig.pg_version`,
  `Cassandra.userConfig.cassandra_version`, `Flink.userConfig.flink_version`,
  `MySQL.userConfig.mysql_version`, `OpenSearch.userConfig.opensearch_version`,
  `Redis.userConfig.redis_version`, `PostgreSQL.userConfig.pg_version`, `Kafka.userConfig.kafka_version`)
- Change `ServiceIntegration`: operator now adopts existing integrations instead of failing with conflict
- Fix `PostgreSQL`: added retry logic for errors during upgrade task
- Add `AlloyDBOmni` field `userConfig.node_count`, type `integer`: Number of nodes for the service
- Add `Kafka` field `userConfig.kafka_diskless`, type `object`: Kafka Diskless configuration values
- Change `MySQL` field `userConfig.mysql.innodb_log_buffer_size`: maximum ~~`4294967295`~~ → `4294967296`
- Add `OpenSearch` field `userConfig.jwt`, type `object`: OpenSearch JWT Configuration
- Change `OpenSearch` field `userConfig.opensearch.knn_memory_circuit_breaker_limit`: minimum ~~`3`~~ → `0`
- Add `PostgreSQL` field `userConfig.node_count`, type `integer`: Number of nodes for the service
- Add `PostgreSQL` field `userConfig.pg.io_combine_limit`, type `integer`: EXPERIMENTAL: Controls the
  largest I/O size in operations that combine I/O in 8kB units
- Add `PostgreSQL` field `userConfig.pg.io_max_combine_limit`, type `integer`: EXPERIMENTAL: Controls
  the largest I/O size in operations that combine I/O in 8kB units, and silently limits the user-settable
  parameter io_combine_limit
- Add `PostgreSQL` field `userConfig.pg.io_max_concurrency`, type `integer`: EXPERIMENTAL: Controls the
  maximum number of I/O operations that one process can execute simultaneously
- Add `PostgreSQL` field `userConfig.pg.io_method`, type `string`: EXPERIMENTAL: Controls the maximum
  number of I/O operations that one process can execute simultaneously
- Add `PostgreSQL` field `userConfig.pg.io_workers`, type `integer`: EXPERIMENTAL: Number of IO worker
  processes, for io_method=worker. Version 18 and up only
- Change `PostgreSQL` field `userConfig.pg.max_connections`: maximum `60000`
- Remove `OpenSearch` field `userConfig.custom_keystores`, type `array`: the field has invalid schema definition
- Add `KafkaTopic` field `config.diskless_enable`, type `boolean`: Indicates whether diskless should
  be enabled
- Remove `KafkaTopic` field `config.inkless_enable`, type `boolean`: Indicates whether inkless should
  be enabled
- Remove `Redis` kind and controller from the operator: use `Valkey` instead for caching services

## v0.33.1 - 2025-10-08

- Fix `PostgreSQL`: resolved panic during upgrade check task fails

## v0.33.0 - 2025-09-30

- **DEPRECATION**: `AlloyDBOmni` is deprecated and entering its end-of-life cycle. See <https://aiven.io/docs/platform/reference/end-of-life> for details
- Add `Kafka` field `userConfig.kafka.log_message_timestamp_after_max_ms`, type `integer`: The maximum
  difference allowed between the timestamp when a broker receives a message and the timestamp specified
  in the message
- Add `Kafka` field `userConfig.kafka.log_message_timestamp_before_max_ms`, type `integer`: The maximum
  difference allowed between the timestamp when a broker receives a message and the timestamp specified
  in the message
- Add `OpenSearch` field `userConfig.custom_keystores`, type `array`: Allow to register custom keystores
  in OpenSearch
- Change `OpenSearch` field `userConfig.opensearch_version`: enum add `2.19`

## v0.32.0 - 2025-09-04

- **BREAKING CHANGE**: Removed unprefixed keys from ServiceUser secrets to resolve environment variable collisions. Previously ServiceUser secrets contained both prefixed keys (e.g., `SERVICEUSER_HOST`, `SERVICEUSER_PASSWORD`) and unprefixed keys (e.g., `HOST`, `PASSWORD`). The unprefixed keys have been removed.
- **Important:** Status conditions `Create`, `Update` and `CreateOrUpdate` (all cases) have been consolidated into `CreatedOrUpdated` due to limitations in reliably determining operation type
- Added secret watcher controller to automatically update resources when their `connInfoSecretSource` secrets change
- Fix `ServiceUser`: retry API calls when password is not received in response
- Add `AlloyDBOmni` field `userConfig.pg.max_sync_workers_per_subscription`, type `integer`: Maximum
  number of synchronization workers per subscription. The default is `2`
- Change `AlloyDBOmni` field `userConfig.pg.max_logical_replication_workers`: maximum ~~`64`~~ → `256`
- Change `AlloyDBOmni` field `userConfig.pg.max_replication_slots`: maximum ~~`64`~~ → `256`
- Change `AlloyDBOmni` field `userConfig.pg.max_worker_processes`: maximum ~~`96`~~ → `288`
- Add `MySQL` field `userConfig.mysql_incremental_backup`, type `object`: MySQL incremental backup configuration
- Add `PostgreSQL` field `userConfig.pg.max_connections`, type `integer`: Sets the PostgreSQL maximum
  number of concurrent connections to the database server
- Add `PostgreSQL` field `userConfig.pg.max_sync_workers_per_subscription`, type `integer`: Maximum number
  of synchronization workers per subscription. The default is `2`
- Change `PostgreSQL` field `userConfig.pg.max_logical_replication_workers`: maximum ~~`64`~~ → `256`
- Change `PostgreSQL` field `userConfig.pg.max_replication_slots`: maximum ~~`64`~~ → `256`
- Change `PostgreSQL` field `userConfig.pg.max_worker_processes`: maximum ~~`96`~~ → `288`
- Change `ServiceIntegrationEndpoint` field `prometheus.basic_auth_password`: maxLength ~~`64`~~ → `256`
- Change `MySQL` field `userConfig.binlog_retention_period`: maximum ~~`86400`~~ → `604800`

## v0.31.0 - 2025-07-25

- `KafkaTopic`: added concurrent reconcilers and optimized API calls
- Upgraded HPA from deprecated `autoscaling/v2beta1` to stable `autoscaling/v2` API
- Added `ServiceUser` field `connInfoSecretSource`: Allows reading passwords from existing secrets for credential management. Supports setting passwords for new users and existing users
- Change `AlloyDBOmni` field `userConfig.pg.max_wal_senders`: maximum ~~`64`~~ → `256`
- Add `Kafka` field `userConfig.single_zone.availability_zone`, type `string`: The availability zone
  to use for the service. This is only used when enabled is set to true
- Change `PostgreSQL` field `userConfig.pg.max_wal_senders`: maximum ~~`64`~~ → `256`
- Add `ClickhouseUser` field `connInfoSecretSource`:  Allows reading passwords from existing secrets for credential management. Supports setting passwords for new users and existing users

## v0.30.0 - 2025-07-03

- Added `powered` field (default: `true`) to control service power state. When `false`, the service is powered off.
  Note: Kafka services without backups will lose topic data on power off. See field description for more information.
- Completely replace the old go client with the new one, which is generated from the OpenAPI spec
- Change `PostgreSQL` field `userConfig.pg_version`: enum remove `12`
- Add `KafkaTopic` field `config.inkless_enable`, type `boolean`: Indicates whether inkless should be enabled
- Add `KafkaTopic` field `config.unclean_leader_election_enable`, type `boolean`: Indicates whether to
  enable replicas not in the ISR set to be elected as leader as a last resort, even though doing so
  may result in data loss
- Refactor `KafkaTopic`: replace HTTP client with code-generated one to improve maintainability and type safety
- Add kind: `KafkaNativeACL`. Creates and manages Kafka-native access control lists (ACLs) for an Aiven for Apache Kafka® service.
- Add key `OPENSEARCH_URI` to `OpenSearch` service secrets: Contains the OpenSearch service URI.
- Change `KafkaSchema` fields `schemaType` and `subjectName` to be immutable since these fields cannot be modified after creation in the Kafka Schema Registry API
- Improve `KafkaSchema` controller: optimize polling and add better error handling
- Improve `KafkaTopic`: better handle API 5xx errors.
- Improve `KafkaConnector`: better handle API 404 and 5xx errors.
- Fix webhooks `containerPort` configuration not being properly applied in deployment template
- Change `AlloyDBOmni`, `Cassandra`, `Clickhouse`, `Flink`, `Grafana`, `KafkaConnect`, `Kafka`, `MySQL`, `OpenSearch`, `PostgreSQL`, `Redis`, `Valkey` field `userConfig.ip_filter`: maxItems ~~`2048`~~ → `8000`
- Add `Clickhouse` field `userConfig.enable_ipv6`, type `boolean`: Register AAAA DNS records for the
  service, and allow IPv6 packets to service ports
- Add `OpenSearch` field `userConfig.opensearch.cluster.filecache.remote_data_ratio`, type `number`:
  Defines a limit of how much total remote data can be referenced as a ratio of the size of the disk
  reserved for the file cache
- Add `OpenSearch` field `userConfig.opensearch.cluster.remote_store`, type `object`: no description
- Add `OpenSearch` field `userConfig.opensearch.enable_snapshot_api`, type `boolean`: Enable/Disable
  snapshot API for custom repositories, this requires security management to be enabled
- Add `OpenSearch` field `userConfig.opensearch.node.search.cache.size`, type `string`: Defines a limit
  of how much total remote data can be referenced as a ratio of the size of the disk reserved for
  the file cache
- Add `OpenSearch` field `userConfig.opensearch.remote_store`, type `object`: no description

## v0.29.0 - 2025-04-29

- Added retry logic to the `ServiceIntegration` controller
- Made `ConnectionPool` username field optional, allowing connection pools to use the credentials of the connecting client instead of a fixed service user
- Add `Kafka` field `userConfig.kafka_rest_config.consumer_idle_disconnect_timeout`, type `integer`:
  Specifies the maximum duration (in seconds) a client can remain idle before it is deleted
- Change `ServiceIntegration` field `clickhouseKafka.tables`: maxItems ~~`100`~~ → `400`
- Add `Valkey` field `userConfig.enable_ipv6`, type `boolean`: Register AAAA DNS records for the service,
  and allow IPv6 packets to service ports
- Add `Valkey` field `userConfig.valkey_active_expire_effort`, type `integer`: Valkey reclaims expired
  keys both when accessed and in the background
- Add `OpenSearch` field `userConfig.azure_migration.readonly`, type `boolean`: Whether the repository
  is read-only
- Add `OpenSearch` field `userConfig.gcs_migration.readonly`, type `boolean`: Whether the repository
  is read-only
- Add `OpenSearch` field `userConfig.opensearch.disk_watermarks`, type `object`: Watermark settings
- Add `OpenSearch` field `userConfig.s3_migration.readonly`, type `boolean`: Whether the repository is
  read-only
- Add `AlloyDBOmni` field `userConfig.pgaudit`, type `object`: System-wide settings for the pgaudit extension
- Add `Clickhouse` field `userConfig.backup_hour`, type `integer`: The hour of day (in UTC) when backup
  for the service is started
- Add `Clickhouse` field `userConfig.backup_minute`, type `integer`: The minute of an hour when backup
  for the service is started
- Add `Kafka` field `userConfig.kafka_connect_plugin_versions`, type `array`: The plugin selected by the user
- Change `Kafka` field `userConfig.kafka_version`: enum add `3.9`
- Add `OpenSearch` field `userConfig.opensearch.enable_searchable_snapshots`, type `boolean`: Enable
  searchable snapshots
- Change `PostgreSQL` field `userConfig.pgaudit.log_level`: enum add `debug1`, `debug2`, `debug3`, `debug4`,
  `debug5`, `info`, `log`, `notice`

## v0.28.0 - 2025-02-17

- Add kind: `AlloyDBOmni`
- Deprecate `Redis`: use `Valkey` instead. Please follow [these](https://aiven.io/docs/products/caching/howto/upgrade-aiven-for-caching-to-valkey#upgrade-service) instructions to upgrade your service to Valkey
- Deprecate `Cassandra`, see Aiven platform [end-of-life](https://aiven.io/docs/platform/reference/end-of-life) policy.
- Change `Cassandra` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Change `Clickhouse` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Change `Flink` field `userConfig.custom_code`: immutable `true`
- Change `Flink` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Add `Grafana` field `userConfig.dashboard_scenes_enabled`, type `boolean`: Enable use of the Grafana
  Scenes Library as the dashboard engine. i.e
- Change `Grafana` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Add `KafkaConnect` field `userConfig.plugin_versions`, type `array`: The plugin selected by the user
- Change `KafkaConnect` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Change `Kafka` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Change `MySQL` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Add `OpenSearch` field `userConfig.opensearch.cluster.search.request.slowlog`, type `object`
- Add `OpenSearch` field `userConfig.opensearch.enable_remote_backed_storage`, type `boolean`: Enable
  remote-backed storage
- Change `OpenSearch` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Change `PostgreSQL` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Change `Redis` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Change `ServiceIntegration` field `logs.elasticsearch_index_prefix`: pattern `^[a-z0-9][a-z0-9-_.]+$`
- Change `Valkey` field `userConfig.ip_filter`: maxItems ~~`1024`~~ → `2048`
- Add `Valkey` field `userConfig.frequent_snapshots`, type `boolean`: When enabled, Valkey will create
  frequent local RDB snapshots
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.internal_authentication_backend_limiting.allowed_tries`:
  maximum ~~`2147483647`~~ → `32767`
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.ip_rate_limiting`: deprecated
- Add `Database` field `databaseName` type `string`: DatabaseName is the name of the database to be created.

## v0.27.0 - 2025-01-16

- Add `ServiceIntegrationEndpoint` field `datadog.extra_tags_prefix`, type `string`: Extra tags prefix.
  Defaults to aiven
- Change `Flink` field `userConfig.flink_version`: enum add `1.20`
- Add `OpenSearch` field `userConfig.opensearch_dashboards.multiple_data_source_enabled`, type `boolean`:
  Enable or disable multiple data sources in OpenSearch Dashboards
- Change `OpenSearch` field `userConfig.opensearch_dashboards.max_old_space_size`: maximum ~~`2048`~~
  → `4096`
- Change `PostgreSQL` field `userConfig.pg_version`: enum add `17`
- Add `PostgreSQL` field `userConfig.pg.password_encryption`, type `string`: Chooses the algorithm for
  encrypting passwords
- Add `OpenSearch` field `userConfig.opensearch.cluster.routing.allocation.balance.prefer_primary`, type
  `boolean`: When set to true, OpenSearch attempts to evenly distribute the primary shards between
  the cluster nodes
- Add `OpenSearch` field `userConfig.opensearch.segrep`, type `object`: Segment Replication Backpressure
  Settings
- Add `Flink` field `userConfig.custom_code`, type `boolean`: Enable to upload Custom JARs for Flink
  applications
- Add kind: `Valkey`

## v0.26.0 - 2024-11-21

- Add kind: `Flink`
- Add `Clickhouse` field `userConfig.recovery_basebackup_name`, type `string`: Name of the basebackup
  to restore in forked service
- Add `Grafana` field `userConfig.auth_generic_oauth.use_refresh_token`, type `boolean`: Set to true
  to use refresh token and check access token expiration
- Add `Kafka` field `userConfig.schema_registry_config.retriable_errors_silenced`, type `boolean`: If
  enabled, kafka errors which can be retried or custom errors specified for the service will not be
  raised, instead, a warning log is emitted
- Add `Kafka` field `userConfig.schema_registry_config.schema_reader_strict_mode`, type `boolean`: If
  enabled, causes the Karapace schema-registry service to shutdown when there are invalid schema records
  in the `_schemas` topic
- Add `Kafka` field `userConfig.single_zone`, type `object`: Single-zone configuration
- Change `Kafka` field `userConfig.kafka_version`: enum remove `3.5`, `3.6`
- Add `MySQL` field `userConfig.mysql.log_output`, type `string`: The slow log output destination when
  slow_query_log is ON
- Add `OpenSearch` field `userConfig.azure_migration.indices`, type `string`: A comma-delimited list
  of indices to restore from the snapshot. Multi-index syntax is supported
- Add `OpenSearch` field `userConfig.gcs_migration.indices`, type `string`: A comma-delimited list of
  indices to restore from the snapshot. Multi-index syntax is supported
- Add `OpenSearch` field `userConfig.s3_migration.indices`, type `string`: A comma-delimited list of
  indices to restore from the snapshot. Multi-index syntax is supported
- Change `PostgreSQL` field `userConfig.additional_backup_regions`: deprecated
- Add `OpenSearch` field `userConfig.azure_migration.restore_global_state`, type `boolean`: If true,
  restore the cluster state. Defaults to false
- Add `OpenSearch` field `userConfig.gcs_migration.restore_global_state`, type `boolean`: If true, restore
  the cluster state. Defaults to false
- Add `OpenSearch` field `userConfig.opensearch.search_backpressure`, type `object`: Search Backpressure
  Settings
- Add `OpenSearch` field `userConfig.opensearch.shard_indexing_pressure`, type `object`: Shard indexing
  back pressure settings
- Add `OpenSearch` field `userConfig.s3_migration.restore_global_state`, type `boolean`: If true, restore
  the cluster state. Defaults to false
- Change `Redis` field `userConfig.redis_timeout`: maximum ~~`31536000`~~ → `2073600`
- Add `OpenSearch` field `userConfig.azure_migration.include_aliases`, type `boolean`: Whether to restore
  aliases alongside their associated indexes. Default is true
- Add `OpenSearch` field `userConfig.gcs_migration.include_aliases`, type `boolean`: Whether to restore
  aliases alongside their associated indexes. Default is true
- Add `OpenSearch` field `userConfig.s3_migration.include_aliases`, type `boolean`: Whether to restore
  aliases alongside their associated indexes. Default is true
- Add `ServiceIntegration` field `autoscaler`, type `object`: Autoscaler specific user configuration options
- Add `ServiceIntegrationEndpoint` field `autoscaler`, type `object`: Autoscaler configuration values
- Change `Grafana` field `userConfig.alerting_enabled`: deprecated
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.internal_authentication_backend_limiting.allowed_tries`:
  minimum ~~`0`~~ → `1`
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.ip_rate_limiting.block_expiry_seconds`:
  minimum ~~`1`~~ → `0`
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.ip_rate_limiting.time_window_seconds`:
  minimum ~~`1`~~ → `0`
- Change `Cassandra` field `userConfig.cassandra_version`: enum remove `4`
- Change `PostgreSQL` field `userConfig.pg_version`: enum remove `12`
- Add `OpenSearch` field `userConfig.opensearch.search.insights.top_queries`, type `object`

## v0.25.0 - 2024-09-19

- Fix `KafkaTopic`: fails to create a topic with the replication factor set more than running Kafka nodes
- Fix `ServiceIntegration`: sends empty source and destination projects
- Fix `KafkaSchema`: poll resource availability
- Add `KafkaSchema` field `schemaType`, type `string`: Schema type
- Add `Kafka` field `userConfig.follower_fetching`, type `object`: Enable follower fetching
- Add `Kafka` field `userConfig.kafka_sasl_mechanisms`, type `object`: Kafka SASL mechanisms
- Change `Kafka` field `userConfig.kafka.sasl_oauthbearer_sub_claim_name`: pattern ~~`^[^\r\n]*$`~~ →
  `^[^\r\n]*\S[^\r\n]*$`
- Add `MySQL` field `userConfig.migration.ignore_roles`, type `string`: Comma-separated list of database
  roles, which should be ignored during migration (supported by PostgreSQL only at the moment)
- Add `PostgreSQL` field `userConfig.migration.ignore_roles`, type `string`: Comma-separated list of
  database roles, which should be ignored during migration (supported by PostgreSQL only at the moment)
- Add `PostgreSQL` field `userConfig.pgbouncer.max_prepared_statements`, type `integer`: PgBouncer tracks
  protocol-level named prepared statements related commands sent by the client in transaction and
  statement pooling modes when max_prepared_statements is set to a non-zero value
- Add `Redis` field `userConfig.migration.ignore_roles`, type `string`: Comma-separated list of database
  roles, which should be ignored during migration (supported by PostgreSQL only at the moment)
- Add `Redis` field `userConfig.backup_hour`, type `integer`: The hour of day (in UTC) when backup for
  the service is started
- Add `Redis` field `userConfig.backup_minute`, type `integer`: The minute of an hour when backup for
  the service is started
- Add `Grafana` field `userConfig.wal`, type `boolean`: Setting to enable/disable Write-Ahead Logging.
  The default value is false (disabled)
- Add `OpenSearch` field `userConfig.azure_migration`, type `object`: Azure migration settings
- Add `OpenSearch` field `userConfig.gcs_migration`, type `object`: Google Cloud Storage migration settings
- Add `OpenSearch` field `userConfig.index_rollup`, type `object`: Index rollup settings
- Add `OpenSearch` field `userConfig.s3_migration`, type `object`: AWS S3 / AWS S3 compatible migration settings
- Change `OpenSearch` field `userConfig.openid.connect_url`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.opensearch.script_max_compilations_rate`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.saml.idp_metadata_url`: pattern `^[^\r\n]*$`

## v0.24.0 - 2024-07-16

- Fix `PostgreSQL`: wait for a valid backup to create read replica
- Fix `ClickhouseGrant`: grant privileges for an unknown table (Clickhouse can do that)
- Fix `ClickhouseGrant`: track the state to revoke only known privileges
- Add `Cassandra` field `userConfig.cassandra.read_request_timeout_in_ms`, type `integer`: How long the
  coordinator waits for read operations to complete before timing it out
- Add `Cassandra` field `userConfig.cassandra.write_request_timeout_in_ms`, type `integer`: How long
  the coordinator waits for write requests to complete with at least one node in the local datacenter
- Add `OpenSearch` field `userConfig.opensearch.knn_memory_circuit_breaker_enabled`, type `boolean`:
  Enable or disable KNN memory circuit breaker. Defaults to true
- Add `OpenSearch` field `userConfig.opensearch.knn_memory_circuit_breaker_limit`, type `integer`: Maximum
  amount of memory that can be used for KNN index. Defaults to 50% of the JVM heap size
- Change `PostgreSQL` field `userConfig.pg.log_line_prefix`: enum ~~`['%m [%p] %q[user=%u,db=%d,app=%a]
', '%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h ', 'pid=%p,user=%u,db=%d,app=%a,client=%h ']`~~
  → `['%m [%p] %q[user=%u,db=%d,app=%a] ', '%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h ',
'pid=%p,user=%u,db=%d,app=%a,client=%h ', 'pid=%p,user=%u,db=%d,app=%a,client=%h,txid=%x,qid=%Q ']`

## v0.23.0 - 2024-07-12

- Ignore `http.StatusBadRequest` on `ClickhouseGrant` deletion
- Retry conflict error when k8s object saved to the storage
- Fix `ClickhouseGrant` invalid remote and local privileges comparison
- Fix `ClickhouseGrant`: doesn't escape role name to grant
- Fix `ClickhouseUser`: password was reset due to an incorrect processing cycle

## v0.22.0 - 2024-07-02

- Ignore `ClickhouseRole` deletion error (missing database)
- Ignore `ClickhouseGrant` deletion errors (missing database, service, role)
- Do not block service operations in `REBALANCING` state

## v0.21.0 - 2024-06-25

- Add kind: `ClickhouseGrant`
- Add `KafkaConnect` field `userConfig.secret_providers`, type `array`: Configure external secret providers
  in order to reference external secrets in connector configuration
- Add `Kafka` field `userConfig.kafka_connect_secret_providers`, type `array`: Configure external secret
  providers in order to reference external secrets in connector configuration
- Add `Kafka` field `userConfig.letsencrypt_sasl_privatelink`, type `boolean`: Use Letsencrypt CA for
  Kafka SASL via Privatelink
- Add `ServiceIntegration` field `datadog.mirrormaker_custom_metrics`, type `array`: List of custom metrics
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.consumer_auto_offset_reset`, type
  `string`: Set where consumer starts to consume data
- Add `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.consumer_max_poll_records`, type
  `integer`: Set consumer max.poll.records. The default is 500
- Change `PostgreSQL` field `userConfig.pgaudit`: deprecated
- Breaking change `ServiceIntegrationEndpoint` field `externalPostgresql.ssl_mode`: enum ~~`[allow, disable, prefer,
require, verify-ca, verify-full]`~~ → `[require, verify-ca, verify-full]`

## v0.20.0 - 2024-06-05

- Add kind: `ServiceIntegrationEndpoint`
- Add `ServiceIntegration` `flink_external_postgresql` type
- Add `ServiceIntegration` field `datadog.datadog_pgbouncer_enabled`, type `boolean`: Enable Datadog
  PgBouncer Metric Tracking
- Fix `ServiceIntegration` deletion when instance has no id set
- Fix service types `disk_space` field validation
- Fix resources `project`, `serviceName` fields validation
- Fix `ConnectionPool` doesn't check service user precondition
- Remove `CA_CERT` secret key for `Grafana`, `OpenSearch`, `Redis`, and `Clickhouse`. Can't be used with these service types
  ddog-gov.com, us3.datadoghq.com, us5.datadoghq.com]`
- Change `ServiceIntegrationEndpoint` field `externalKafka.ssl_endpoint_identification_algorithm`: enum
  ~~`[, https]`~~ → `[https]`
- Remove `ClickhouseUser` webhook. Doesn't do any validation or mutation
- Change `Kafka` field `userConfig.kafka_version`: enum ~~`[3.4, 3.5, 3.6]`~~ → `[3.4, 3.5, 3.6, 3.7]`
- Change `ServiceIntegrationEndpoint` field `datadog.site`: enum ~~`[datadoghq.com, datadoghq.eu, ddog-gov.com,
us3.datadoghq.com, us5.datadoghq.com]`~~ → `[ap1.datadoghq.com, datadoghq.com, datadoghq.eu,
- Move immutable fields validation from webhooks to CRD validation rules

## v0.19.0 - 2024-04-18

- Add kind: `ClickhouseRole`
- Unified User-Agent format with the Terraform Provider
- Unify cluster role permissions
- Add missing role permissions to `KafkaACL`

## v0.18.1 - 2024-04-02

- Add `KafkaSchemaRegistryACL` kind
- Add `ClickhouseDatabase` kind
- Fix secret creation for kinds with no secrets
- Include the Kubernetes version in the Go client's user agent
- Replace `Database` kind validations and default values with CRD validation rules
- Perform upgrade tasks to check if PG service can be upgraded before updating the service
- Expose project CA certificate to service secrets: `REDIS_CA_CERT`, `MYSQL_CA_CERT`, etc.
- Add `KafkaTopic` field `config.local_retention_bytes`, type `integer`: local.retention.bytes value
- Add `KafkaTopic` field `config.local_retention_ms`, type `integer`: local.retention.ms value
- Add `KafkaTopic` field `config.remote_storage_enable`, type `boolean`: remote_storage_enable
- Change `Cassandra` field `userConfig.cassandra_version`: pattern `^[0-9]+(\.[0-9]+)?$`
- Change `Cassandra` field `userConfig.project_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Cassandra` field `userConfig.service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Cassandra` field `userConfig.service_to_join_with`: pattern `^[a-z][-a-z0-9]{0,63}$`
- Change `Clickhouse` field `userConfig.project_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Clickhouse` field `userConfig.service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Grafana` field `userConfig.project_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Grafana` field `userConfig.service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Kafka` field `userConfig.kafka.sasl_oauthbearer_expected_audience`: pattern `^[^\r\n]*$`
- Change `Kafka` field `userConfig.kafka.sasl_oauthbearer_expected_issuer`: pattern `^[^\r\n]*$`
- Change `Kafka` field `userConfig.kafka.sasl_oauthbearer_sub_claim_name`: pattern `^[^\r\n]*$`
- Change `MySQL` field `userConfig.mysql.default_time_zone`: pattern `^([-+][\d:]*|[\w/]*)$`
- Change `MySQL` field `userConfig.project_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `MySQL` field `userConfig.service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `OpenSearch` field `userConfig.openid.client_id`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.openid.client_secret`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.openid.header`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.openid.jwt_header`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.openid.jwt_url_parameter`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.openid.roles_key`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.openid.scope`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.openid.subject_key`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.project_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `OpenSearch` field `userConfig.saml.idp_entity_id`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.saml.roles_key`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.saml.sp_entity_id`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.saml.subject_key`: pattern `^[^\r\n]*$`
- Change `OpenSearch` field `userConfig.service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `PostgreSQL` field `userConfig.pg.timezone`: pattern `^[\w/]*$`
- Change `PostgreSQL` field `userConfig.pg_service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `PostgreSQL` field `userConfig.project_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `PostgreSQL` field `userConfig.service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Redis` field `userConfig.project_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Change `Redis` field `userConfig.service_to_fork_from`: pattern `^[a-z][-a-z0-9]{0,63}$|^$`
- Add `OpenSearch` field `userConfig.opensearch.plugins_alerting_filter_by_backend_roles`, type `boolean`:
  Enable or disable filtering of alerting by backend roles. Requires Security plugin
- Change `Redis` field `userConfig.redis_notify_keyspace_events`: pattern ~~`^[KEg\$lshzxeA]*$`~~ →
  `^[KEg\$lshzxentdmA]*$`
- Add `PostgreSQL` field `userConfig.pgaudit`, type `object`: System-wide settings for the pgaudit extension
- Add `ServiceIntegration` field `datadog.opensearch.cluster_stats_enabled`, type `boolean`: Enable Datadog
  Opensearch Cluster Monitoring

## v0.17.0 - 2024-02-01

- Bump k8s deps to 1.26.13
- Add `OpenSearch` field `userConfig.opensearch.enable_security_audit`, type `boolean`: Enable/Disable
  security audit
- Add `Kafka` field `userConfig.kafka_rest_config.name_strategy`, type `string`: Name strategy to use
  when selecting subject for storing schemas
- Add `Redis` field `userConfig.redis_version`, type `string`: Redis major version
- Add `Grafana` field `userConfig.auth_github.auto_login`, type `boolean`: Allow users to bypass the
  login screen and automatically log in
- Add `Grafana` field `userConfig.auth_github.skip_org_role_sync`, type `boolean`: Stop automatically
  syncing user roles
- Change `Clickhouse` field `userConfig.additional_backup_regions`: deprecated
- Change `Grafana` field `userConfig.additional_backup_regions`: deprecated
- Change `KafkaConnect` field `userConfig.additional_backup_regions`: deprecated
- Change `Kafka` field `userConfig.additional_backup_regions`: deprecated
- Change `OpenSearch` field `userConfig.additional_backup_regions`: deprecated
- Change `Redis` field `userConfig.additional_backup_regions`: deprecated
- Change `Cassandra` field `userConfig.cassandra_version`: enum ~~`[3, 4, 4.1]`~~ → `[4, 4.1]`
- Change `Kafka` field `userConfig.kafka_version`: enum ~~`[3.1, 3.3, 3.4, 3.5, 3.6]`~~ → `[3.4, 3.5, 3.6]`
- Change `PostgreSQL` field `userConfig.pg_version`: enum ~~`[11, 12, 13, 14, 15, 16]`~~ → `[12, 13,
14, 15, 16]`
- Add `Cassandra` field `technicalEmails`, type `array`: Defines the email addresses that will receive
  alerts about upcoming maintenance updates or warnings about service instability
- Add `Clickhouse` field `technicalEmails`, type `array`: Defines the email addresses that will receive
  alerts about upcoming maintenance updates or warnings about service instability
- Add `Grafana` field `technicalEmails`, type `array`: Defines the email addresses that will receive
  alerts about upcoming maintenance updates or warnings about service instability
- Add `KafkaConnect` field `technicalEmails`, type `array`: Defines the email addresses that will receive
  alerts about upcoming maintenance updates or warnings about service instability
- Add `Kafka` field `technicalEmails`, type `array`: Defines the email addresses that will receive alerts
  about upcoming maintenance updates or warnings about service instability
- Add `MySQL` field `technicalEmails`, type `array`: Defines the email addresses that will receive alerts
  about upcoming maintenance updates or warnings about service instability
- Add `OpenSearch` field `technicalEmails`, type `array`: Defines the email addresses that will receive
  alerts about upcoming maintenance updates or warnings about service instability
- Add `PostgreSQL` field `technicalEmails`, type `array`: Defines the email addresses that will receive
  alerts about upcoming maintenance updates or warnings about service instability
- Add `Redis` field `technicalEmails`, type `array`: Defines the email addresses that will receive alerts
  about upcoming maintenance updates or warnings about service instability
- Add `Cassandra` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `Clickhouse` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `ClickhouseUser` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `ConnectionPool` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `Grafana` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `Kafka` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `MySQL` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `OpenSearch` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `PostgreSQL` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `Project` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `Redis` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false
- Add `ServiceUser` field `connInfoSecretTargetDisabled`, type `boolean`: When true, the secret containing
  connection information will not be created, defaults to false

## v0.16.1 - 2023-12-15

- Check VPC for running services before deletion. Prevents VPC from hanging in the DELETING state
- Expose `KAFKA_SCHEMA_REGISTRY_URI` and `KAFKA_REST_URI` to `Kafka` secret
- Expose `CONNECTIONPOOL_NAME` in `ConnectionPool` secret
- Fix `CONNECTIONPOOL_PORT` exposes service port instead of pool port
- Fix `SERVICEUSER_PORT` when `sasl` is the only authentication method
- Change `PostgreSQL` field `userConfig.pg_qualstats.enabled`: deprecated
- Change `PostgreSQL` field `userConfig.pg_qualstats.min_err_estimate_num`: deprecated
- Change `PostgreSQL` field `userConfig.pg_qualstats.min_err_estimate_ratio`: deprecated
- Change `PostgreSQL` field `userConfig.pg_qualstats.track_constants`: deprecated
- Change `PostgreSQL` field `userConfig.pg_qualstats.track_pg_catalog`: deprecated

## v0.16.0 - 2023-12-07

- Set conditions on errors: `Preconditions`, `CreateOrUpdate`, `Delete`. Thanks to @atarax
- Fix object updates lost when reconciler exits before the object is committed
- Add `Kafka` field `userConfig.kafka.transaction_partition_verification_enable`, type `boolean`: Enable
  verification that checks that the partition has been added to the transaction before writing transactional
  records to the partition
- Add `Cassandra` field `userConfig.service_log`, type `boolean`: Store logs for the service so that
  they are available in the HTTP API and console
- Add `Clickhouse` field `userConfig.service_log`, type `boolean`: Store logs for the service so that
  they are available in the HTTP API and console
- Add `Grafana` field `userConfig.service_log`, type `boolean`: Store logs for the service so that they
  are available in the HTTP API and console
- Add `KafkaConnect` field `userConfig.service_log`, type `boolean`: Store logs for the service so that
  they are available in the HTTP API and console
- Add `Kafka` field `userConfig.kafka_rest_config.name_strategy_validation`, type `boolean`: If true,
  validate that given schema is registered under expected subject name by the used name strategy when
  producing messages
- Add `Kafka` field `userConfig.service_log`, type `boolean`: Store logs for the service so that they
  are available in the HTTP API and console
- Add `MySQL` field `userConfig.service_log`, type `boolean`: Store logs for the service so that they
  are available in the HTTP API and console
- Add `OpenSearch` field `userConfig.service_log`, type `boolean`: Store logs for the service so that
  they are available in the HTTP API and console
- Add `PostgreSQL` field `userConfig.pg_qualstats`, type `object`: System-wide settings for the pg_qualstats
  extension
- Add `PostgreSQL` field `userConfig.service_log`, type `boolean`: Store logs for the service so that
  they are available in the HTTP API and console
- Add `Redis` field `userConfig.service_log`, type `boolean`: Store logs for the service so that they
  are available in the HTTP API and console

## v0.15.0 - 2023-11-17

- Upgrade to Go 1.21
- Add option to orphan resources. Thanks to @atarax
- Fix `ServiceIntegration`: do not send empty user config to the API
- Add a format for `string` type fields to the documentation
- Generate CRDs changelog
- Add `Clickhouse` field `userConfig.private_access.clickhouse_mysql`, type `boolean`: Allow clients
  to connect to clickhouse_mysql with a DNS name that always resolves to the service's private IP addresses
- Add `Clickhouse` field `userConfig.privatelink_access.clickhouse_mysql`, type `boolean`: Enable clickhouse_mysql
- Add `Clickhouse` field `userConfig.public_access.clickhouse_mysql`, type `boolean`: Allow clients to
  connect to clickhouse_mysql from the public internet for service nodes that are in a project VPC
  or another type of private network
- Add `Grafana` field `userConfig.unified_alerting_enabled`, type `boolean`: Enable or disable Grafana
  unified alerting functionality
- Add `Kafka` field `userConfig.aiven_kafka_topic_messages`, type `boolean`: Allow access to read Kafka
  topic messages in the Aiven Console and REST API
- Add `Kafka` field `userConfig.kafka.sasl_oauthbearer_expected_audience`, type `string`: The (optional)
  comma-delimited setting for the broker to use to verify that the JWT was issued for one of the
  expected audiences
- Add `Kafka` field `userConfig.kafka.sasl_oauthbearer_expected_issuer`, type `string`: Optional setting
  for the broker to use to verify that the JWT was created by the expected issuer
- Add `Kafka` field `userConfig.kafka.sasl_oauthbearer_jwks_endpoint_url`, type `string`: OIDC JWKS endpoint
  URL. By setting this the SASL SSL OAuth2/OIDC authentication is enabled
- Add `Kafka` field `userConfig.kafka.sasl_oauthbearer_sub_claim_name`, type `string`: Name of the scope
  from which to extract the subject claim from the JWT. Defaults to sub
- Change `Kafka` field `userConfig.kafka_version`: enum ~~`[3.1, 3.3, 3.4, 3.5]`~~ → `[3.1, 3.3, 3.4,
3.5, 3.6]`
- Change `Kafka` field `userConfig.tiered_storage.local_cache.size`: deprecated
- Add `OpenSearch` field `userConfig.opensearch.indices_memory_max_index_buffer_size`, type `integer`:
  Absolute value. Default is unbound. Doesn't work without indices.memory.index_buffer_size
- Add `OpenSearch` field `userConfig.opensearch.indices_memory_min_index_buffer_size`, type `integer`:
  Absolute value. Default is 48mb. Doesn't work without indices.memory.index_buffer_size
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.internal_authentication_backend_limiting.authentication_backend`:
  enum `[internal]`
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.internal_authentication_backend_limiting.type`:
  enum `[username]`
- Change `OpenSearch` field `userConfig.opensearch.auth_failure_listeners.ip_rate_limiting.type`: enum `[ip]`
- Change `OpenSearch` field `userConfig.opensearch.search_max_buckets`: maximum ~~`65536`~~ → `1000000`
- Change `ServiceIntegration` field `kafkaMirrormaker.kafka_mirrormaker.producer_max_request_size`: maximum
  ~~`67108864`~~ → `268435456`

## v0.14.0 - 2023-09-21

- Make `projectVpcId` and `projectVPCRef` mutable
- Fix panic on `nil` user config conversion
- Use aiven-go-client with context support
- Deprecate `Cassandra` kind option `additional_backup_regions`
- Add `Grafana` kind option `auto_login`
- Add `Kafka` kind properties `log_local_retention_bytes`, `log_local_retention_ms`
- Remove `Kafka` kind option `remote_log_storage_system_enable`
- Add `OpenSearch` kind option `auth_failure_listeners`
- Add `OpenSearch` kind [Index State Management](https://opensearch.org/docs/latest/im-plugin/ism/index/) options

## v0.13.0 - 2023-08-18

- Add [TieredStorage](https://github.com/Aiven-Open/tiered-storage-for-apache-kafka) support to `Kafka`
- Add `Kafka` version `3.5`
- Add `Kafka` spec property `scheduled_rebalance_max_delay_ms`
- Mark deprecated `Kafka` spec property `remote_log_storage_system_enable`
- Add `KafkaConnect` spec property `scheduled_rebalance_max_delay_ms`
- Add `OpenSearch` spec property `openid`
- Use updated go client with enhanced retries

## v0.12.3 - 2023-07-13

- Expose `KAFKA_SCHEMA_REGISTRY_HOST` and `KAFKA_SCHEMA_REGISTRY_PORT` for `Kafka`
- Expose `KAFKA_CONNECT_HOST`, `KAFKA_CONNECT_PORT`, `KAFKA_REST_HOST` and `KAFKA_REST_PORT` for `Kafka`. Thanks to @Dariusch

## v0.12.2 - 2023-06-20

- Make conditions and state optional attributes of service status. Thanks to @mortenlj
- Remove deprecated `unclean_leader_election_enable` from `KafkaTopic` kind config
- Expose `KAFKA_SASL_PORT` for `Kafka` kind if `SASL` authentication method is enabled
- Add `redis` options to datadog `ServiceIntegration`
- Add `Cassandra` version `3`
- Add `Kafka` versions `3.1` and `3.4`
- Add `kafka_rest_config.producer_max_request_size` option
- Add `kafka_mirrormaker.producer_compression_type` option

## v0.12.0 - 2023-05-10

- Fix service tags create/update. Thanks to @mortenlj
- Add prefix name option for secrets. Thanks to @jordiclariana
- Add `clusterRole.create` option to Helm chart. Thanks to @ryaneorth
- Use kind name as default prefix for secrets to avoid collisions. Please migrate your applications before legacy names removed
- Fix secrets creation on openshift
- Add `OpenSearch.spec.userConfig.idp_pemtrustedcas_content` option.
  Specifies the PEM-encoded root certificate authority (CA) content for the SAML identity provider (IdP) server verification.

## v0.11.0 - 2023-04-25

- Add `ServiceIntegration` kind `SourceProjectName` and `DestinationProjectName` fields
- Add `ServiceIntegration` fields `MaxLength` validation
- Add `ServiceIntegration` validation: multiple user configs cannot be set
- Fix `ServiceIntegration`, should not require `destinationServiceName` or `sourceEndpointID` field
- Fix `ServiceIntegration`, add missing `external_aws_cloudwatch_metrics` type config serialization
- Update `ServiceIntegration` integration type list
- Add `annotations` and `labels` fields to `connInfoSecretTarget`
- Allow to disable capabilities check to install webhooks. Thanks to @amstee
- Set `OpenSearch.spec.userConfig.opensearch.search_max_buckets` maximum to `65536`

## v0.10.0 - 2023-04-17

- Mark service `plan` as a required field
- Add `minumim`, `maximum` validations for `number` type
- Move helm charts to the operator repository
- Add helm charts generator
- Remove `ip_filter` backward compatibility
- Fix deletion errors omitted
- Add service integration `clickhouseKafka.tables.data_format-property` enum `RawBLOB` value
- Update OpenSearch `userConfig.opensearch.email_sender_username` validation pattern
- Add Kafka `log_cleaner_min_cleanable_ratio` minimum and maximum validation rules
- Remove Kafka version `3.2`, reached EOL
- Remove PostgreSQL version `10`, reached EOL
- Explicitly delete `ProjectVPC` by `ID` to avoid conflicts
- Speed up `ProjectVPC` deletion by exiting on `DELETING` status
- Fix missing RBAC permissions to update finalizers for various controllers
- Refactor `ClickhouseUser` controller
- Mark `ClickhouseUser.spec.project` and `ClickhouseUser.spec.serviceName` as immutable
- Remove deprecated service integration type `signalfx`
- Add build version to the Aiven client user-agent

## v0.9.0 - 2023-03-03

- `AuthSecretRef` fields marked as required
- Generate user configs for existing service integrations: `datadog`, `kafka_connect`, `kafka_logs`, `metrics`
- Add new service integrations: `clickhouse_postgresql`, `clickhouse_kafka`, `clickhouse_kafka`, `logs`, `external_aws_cloudwatch_metrics`
- Add `KafkaTopic.Spec.topicName` field. Unlike the `metadata.name`, supports additional characters and has a longer length.
  `KafkaTopic.Spec.topicName` replaces `metadata.name` in future releases and will be marked as required.
- Accept `false` value for `termination_protection` property
- Fix `min_cleanable_dirty_ratio`. Thanks to @TV2rd

## v0.8.0 - 2023-02-15

**Important:** This release brings breaking changes to the `userConfig` property.
After new charts are installed, update your existing instances manually using the `kubectl edit` command
according to the [API reference](https://aiven.github.io/aiven-operator/api-reference/).

**Note:** It is now recommended to disable webhooks for Kubernetes version 1.25 and higher,
as native [CRD validation rules](https://kubernetes.io/blog/2022/09/23/crd-validation-rules-beta/) are used.

- **Breaking change:** `ip_filter` field is now of `object` type
- **Breaking change:** Update user configs for following kinds: PostgreSQL, Kafka, KafkaConnect, Redis, Clickhouse, OpenSearch
- Add CRD validation rules for immutable fields
- Add user config field validations (enum, minimum, maximum, minLength, and others)
- Add `serviceIntegrations` on service types. Only the `read_replica` type is available.
- Add KafkaTopic `min_cleanable_dirty_ratio` config field support
- Add Clickhouse `spec.disk_space` property
- Use updated aiven-go-client with retries
- Add `linux/amd64` build. Thanks to @christoffer-eide

## v0.7.1 - 2023-01-24

- Add Cassandra Kind
- Add Grafana Kind
- Recreate Kafka ACL if modified.
  Note: Modification of ACL created prior to v0.5.1 won't delete existing instance at Aiven.
  It must be deleted manually.
- Fix MySQL webhook

## v0.6.0 - 2023-01-16

- Remove `never` from choices of maintenance dow
- Add `development` flag to configure logger's behavior
- Add user config generator (see `make generate-user-configs`)
- Add `genericServiceHandler` to generalize service management
- Add MySQL Kind

## v0.5.2 - 2022-12-09

- Fix deployment release manifest generation

## v0.5.1 - 2022-11-28

- Fix `KafkaACL` deletion

## v0.5.0 - 2022-11-27

- Add ability to link resources through the references
- Add `ProjectVPCRef` property to `Kafka`, `OpenSearch`, `Clickhouse` and `Redis` kinds
  to get `ProjectVPC` ID when resource is ready
- Improve `ProjectVPC` deletion, deletes by ID first if possible, then tries by name
- Fix `client.Object` storage update data loss

## v0.4.0 - 2022-08-04

- Upgrade to Go 1.18
- Add support for connection pull incoming user
- Fix typo on config/samples/kafka disk_space
- Add tags support for project and service resources
- Enable termination protection

## v0.2.0 - 2021-11-17

features:

- add Redis CRD

improvements:

- watch CRDs to reconcile token secrets

fixes:

- fix RBACs of KafkaACL CRD

## v0.1.1 - 2021-09-13

improvements:

- update helm installation docs

fixes:

- fix typo in a kafka-connector kuttl test

## v0.1.0 - 2021-09-10

features:

- initial release
