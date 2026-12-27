package admission

import (
	"slices"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// immutable is the case for a field that cannot change after creation.
func immutable(path string, other any) ruleCase {
	return ruleCase{path: path, message: "Value is immutable", change: set(path, other)}
}

// serviceRules are the cases every service kind shares.
var serviceRules = []ruleCase{
	immutable("spec.project", "other-project"),
	immutable("spec.serviceIntegrations", []any{map[string]any{
		"integrationType":   "read_replica",
		"sourceServiceName": "other-source",
	}}),
	{
		path:    "spec",
		message: "set projectVpcId or projectVPCRef, not both",
		on:      onCreate,
		change: all(
			set("spec.projectVpcId", "my-vpc-id"),
			set("spec.projectVPCRef", map[string]any{"name": "my-vpc"}),
		),
	},
}

// connInfoSecretRules are the cases every kind with connInfoSecretTargetDisabled shares.
var connInfoSecretRules = []ruleCase{
	immutable("spec.connInfoSecretTarget.name", "other-secret"),
	{
		path:    "spec.connInfoSecretTargetDisabled",
		message: "connInfoSecretTargetDisabled is immutable.",
		change:  set("spec.connInfoSecretTargetDisabled", true),
	},
	{
		path:    "spec",
		message: "connInfoSecretTargetDisabled can only be set during resource creation.",
		change:  unset("spec.connInfoSecretTargetDisabled"),
	},
	{
		path:    "spec",
		message: "connInfoSecretTargetDisabled can only be set during resource creation.",
		before:  unset("spec.connInfoSecretTargetDisabled"),
		change:  set("spec.connInfoSecretTargetDisabled", true),
	},
}

// columnsWithoutTable is a ClickhouseGrant privilege that names columns of no table.
var columnsWithoutTable = []any{map[string]any{
	"database":   "my-database",
	"grantees":   []any{map[string]any{"user": "my-user"}},
	"privileges": []any{"SELECT"},
	"columns":    []any{"my-column"},
}}

// rulesByKind has an entry for every kind and a case for every CEL rule in its CRD.
var rulesByKind = map[string]kindCases{
	"Clickhouse": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  project_to_fork_from: my-project
  service_to_fork_from: my-service
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.project_to_fork_from", "other-project"),
			immutable("spec.userConfig.service_to_fork_from", "other-service"),
		}),
	},
	"ClickhouseDatabase": {
		spec: `
project: my-project
serviceName: my-service
databaseName: my-database
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.databaseName", "other-database"),
			{
				path:    "spec",
				message: "databaseName is required once set",
				change:  unset("spec.databaseName"),
			},
		},
	},
	"ClickhouseGrant": {
		spec: `
project: my-project
serviceName: my-service
privilegeGrants:
  - database: my-database
    table: my-table
    grantees:
      - user: my-user
    privileges:
      - SELECT
    columns:
      - my-column
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			{
				path:    "spec.privilegeGrants[]",
				message: "`table` must be set if `columns` are set",
				on:      onCreate,
				change:  set("spec.privilegeGrants", columnsWithoutTable),
			},
			{
				path:    "status.state.privilegeGrants[]",
				message: "`table` must be set if `columns` are set",
				on:      onStatusUpdate,
				change: set("status", map[string]any{
					"conditions": []any{},
					"state":      map[string]any{"privilegeGrants": columnsWithoutTable},
				}),
			},
		},
	},
	"ClickhouseRole": {
		spec: `
project: my-project
serviceName: my-service
role: my-role
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.role", "other-role"),
		},
	},
	"ClickhouseUser": {
		spec: `
project: my-project
serviceName: my-service
username: my-user
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
`,
		rules: slices.Concat(connInfoSecretRules, []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.username", "other-user"),
		}),
	},
	"ConnectionPool": {
		spec: `
project: my-project
serviceName: my-service
databaseName: my-database
username: my-user
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
`,
		rules: slices.Concat(connInfoSecretRules, []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			{
				path:    "spec.databaseName",
				message: "databaseName is immutable",
				change:  set("spec.databaseName", "other-database"),
			},
			{
				path:    "spec.username",
				message: "username is immutable",
				change:  set("spec.username", "other-user"),
			},
			{
				path:    "spec",
				message: "username is immutable",
				change:  unset("spec.username"),
			},
			{
				path:    "spec",
				message: "username is immutable",
				before:  unset("spec.username"),
				change:  set("spec.username", "other-user"),
			},
		}),
	},
	"Database": {
		spec: `
project: my-project
serviceName: my-service
databaseName: my-database
lcCollate: en_US.UTF-8
lcCtype: en_US.UTF-8
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.databaseName", "other-database"),
			immutable("spec.lcCollate", "C"),
			immutable("spec.lcCtype", "C"),
			{
				path:    "spec",
				message: "databaseName can only be set during resource creation.",
				change:  unset("spec.databaseName"),
			},
			{
				path:    "spec",
				message: "databaseName can only be set during resource creation.",
				before:  unset("spec.databaseName"),
				change:  set("spec.databaseName", "other-database"),
			},
		},
	},
	"Flink": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  custom_code: false
  flink_version: "1.19"
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.custom_code", true),
			immutable("spec.userConfig.flink_version", "1.20"),
		}),
	},
	"Grafana": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  project_to_fork_from: my-project
  service_to_fork_from: my-service
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.project_to_fork_from", "other-project"),
			immutable("spec.userConfig.service_to_fork_from", "other-service"),
		}),
	},
	"Kafka": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  inkless:
    enabled: false
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.inkless.enabled", true),
		}),
	},
	"KafkaACL": {
		spec: `
project: my-project
serviceName: my-service
permission: read
topic: my-topic
username: my-user
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
		},
	},
	"KafkaConnect": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
`,
		rules: serviceRules,
	},
	"KafkaConnector": {
		spec: `
project: my-project
serviceName: my-service
connectorClass: com.example.Connector
userConfig: {}
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
		},
	},
	"KafkaNativeACL": {
		spec: `
project: my-project
serviceName: my-service
operation: Read
patternType: LITERAL
permissionType: ALLOW
principal: User:my-user
resourceName: my-topic
resourceType: Topic
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			{
				path:    "spec",
				message: "Value is immutable",
				change:  set("spec.principal", "User:other-user"),
			},
		},
	},
	"KafkaQuota": {
		spec: `
project: my-project
serviceName: my-service
user: my-user
clientId: my-client
consumerByteRate: 1000
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.user", "other-user"),
			immutable("spec.clientId", "other-client"),
			{
				path:    "spec",
				message: "At least one of user or clientId must be set",
				on:      onCreate,
				change:  all(unset("spec.user"), unset("spec.clientId")),
			},
			{
				path:    "spec",
				message: "At least one of consumerByteRate, producerByteRate or requestPercentage must be set",
				on:      onCreate,
				change:  unset("spec.consumerByteRate"),
			},
		},
	},
	"KafkaSchema": {
		spec: `
project: my-project
serviceName: my-service
subjectName: my-subject
schemaType: JSON
schema: "{}"
references:
  - name: my-reference
    kafkaSchemaRef:
      name: other-schema
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.subjectName", "other-subject"),
			immutable("spec.schemaType", "PROTOBUF"),
			{
				path:    rootPath,
				message: "kafkaSchemaRef cannot point to the KafkaSchema itself",
				on:      onCreate,
				change: func(t *testing.T, obj *unstructured.Unstructured) {
					set("spec.references", []any{map[string]any{
						"name":           "my-reference",
						"kafkaSchemaRef": map[string]any{"name": obj.GetName()},
					}})(t, obj)
				},
			},
			{
				path:    "spec",
				message: "references are only supported for PROTOBUF and JSON schema types",
				on:      onCreate,
				change:  set("spec.schemaType", "AVRO"),
			},
			{
				path:    "spec.references[]",
				message: "set both subject and version, or set kafkaSchemaRef, but not both",
				on:      onCreate,
				change: set("spec.references", []any{map[string]any{
					"name":    "my-reference",
					"subject": "my-subject",
				}}),
			},
		},
	},
	"KafkaSchemaRegistryACL": {
		spec: `
project: my-project
serviceName: my-service
permission: schema_registry_read
resource: "Subject:my-subject"
username: my-user
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.permission", "schema_registry_write"),
			immutable("spec.resource", "Subject:other-subject"),
			immutable("spec.username", "other-user"),
		},
	},
	"KafkaTopic": {
		spec: `
project: my-project
serviceName: my-service
topicName: my-topic
partitions: 1
replication: 2
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.topicName", "other-topic"),
		},
	},
	"MySQL": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  admin_password: my-password
  admin_username: my-admin
  project_to_fork_from: my-project
  recovery_target_time: "2026-01-01T00:00:00Z"
  service_to_fork_from: my-service
  mysql:
    lower_case_table_names: 0
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.project_to_fork_from", "other-project"),
			immutable("spec.userConfig.service_to_fork_from", "other-service"),
			immutable("spec.userConfig.admin_password", "other-password"),
			immutable("spec.userConfig.admin_username", "other-admin"),
			immutable("spec.userConfig.recovery_target_time", "2026-02-02T00:00:00Z"),
			immutable("spec.userConfig.mysql.lower_case_table_names", int64(1)),
			{
				path:    "spec",
				message: "migrationSecretSource and userConfig.migration are mutually exclusive; set only one",
				on:      onCreate,
				change: all(
					set("spec.migrationSecretSource", map[string]any{"name": "my-source"}),
					set("spec.userConfig.migration", map[string]any{"host": "example.com", "port": int64(5432)}),
				),
			},
		}),
	},
	"OpenSearch": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  project_to_fork_from: my-project
  service_to_fork_from: my-service
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.project_to_fork_from", "other-project"),
			immutable("spec.userConfig.service_to_fork_from", "other-service"),
		}),
	},
	"OpenSearchACLConfig": {
		spec: `
project: my-project
serviceName: my-service
enabled: true
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
		},
	},
	"OrganizationProject": {
		spec: `
projectId: my-project
organizationId: my-organization
parentId: my-parent
billingGroupId: my-billing-group
technicalEmails:
  - one@example.com
  - two@example.com
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
`,
		rules: slices.Concat(connInfoSecretRules, []ruleCase{
			immutable("spec.projectId", "other-project"),
			immutable("spec.organizationId", "other-organization"),
			{
				path:    "spec.technicalEmails",
				message: "Emails must be unique",
				on:      onCreate,
				change:  set("spec.technicalEmails", []any{"one@example.com", "one@example.com"}),
			},
		}),
	},
	"PostgreSQL": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  admin_password: my-password
  admin_username: my-admin
  project_to_fork_from: my-project
  recovery_target_time: "2026-01-01T00:00:00Z"
  service_to_fork_from: my-service
  pg_service_to_fork_from: my-service
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.project_to_fork_from", "other-project"),
			immutable("spec.userConfig.service_to_fork_from", "other-service"),
			immutable("spec.userConfig.admin_password", "other-password"),
			immutable("spec.userConfig.admin_username", "other-admin"),
			immutable("spec.userConfig.recovery_target_time", "2026-02-02T00:00:00Z"),
			immutable("spec.userConfig.pg_service_to_fork_from", "other-service"),
			{
				path:    "spec",
				message: "migrationSecretSource and userConfig.migration are mutually exclusive; set only one",
				on:      onCreate,
				change: all(
					set("spec.migrationSecretSource", map[string]any{"name": "my-source"}),
					set("spec.userConfig.migration", map[string]any{"host": "example.com", "port": int64(5432)}),
				),
			},
		}),
	},
	"Project": {
		spec: `
billingGroupId: 00000000-0000-4000-8000-000000000001
copyFromProject: my-project
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
`,
		rules: slices.Concat(connInfoSecretRules, []ruleCase{
			immutable("spec.billingGroupId", "00000000-0000-4000-8000-000000000002"),
			immutable("spec.copyFromProject", "other-project"),
		}),
	},
	"ProjectVPC": {
		spec: `
project: my-project
cloudName: google-europe-west1
networkCidr: 10.0.0.0/24
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.cloudName", "google-europe-west3"),
			immutable("spec.networkCidr", "10.1.0.0/24"),
		},
	},
	"ServiceIntegration": {
		spec: `
project: my-project
integrationType: datadog
sourceProjectName: my-project
sourceServiceName: my-service
sourceEndpointID: my-endpoint
destinationProjectName: my-project
destinationServiceName: my-service
destinationEndpointRef:
  name: my-endpoint
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.integrationType", "logs"),
			immutable("spec.sourceProjectName", "other-project"),
			immutable("spec.sourceServiceName", "other-service"),
			immutable("spec.sourceEndpointID", "other-endpoint"),
			immutable("spec.destinationProjectName", "other-project"),
			immutable("spec.destinationServiceName", "other-service"),
			immutable("spec.destinationEndpointRef", map[string]any{"name": "other-endpoint"}),
			{
				path:    "spec.destinationEndpointId",
				message: "Value is immutable",
				before:  all(unset("spec.destinationEndpointRef"), set("spec.destinationEndpointId", "my-endpoint")),
				change:  set("spec.destinationEndpointId", "other-endpoint"),
			},
			{
				path:    "spec",
				message: "destinationEndpointId and destinationEndpointRef are mutually exclusive",
				on:      onCreate,
				change:  set("spec.destinationEndpointId", "my-endpoint"),
			},
			{
				path:    "spec.destinationEndpointRef",
				message: "destinationEndpointRef.name must not contain a namespace",
				on:      onCreate,
				change:  set("spec.destinationEndpointRef.name", "my-namespace/my-endpoint"),
			},
		},
	},
	"ServiceIntegrationEndpoint": {
		spec: `
project: my-project
endpointName: my-endpoint
endpointType: datadog
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.endpointName", "other-endpoint"),
			immutable("spec.endpointType", "rsyslog"),
		},
	},
	"ServiceUser": {
		spec: `
project: my-project
serviceName: my-service
username: my-user
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
`,
		rules: slices.Concat(connInfoSecretRules, []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			{
				path:    "spec.username",
				message: "username is immutable.",
				change:  set("spec.username", "other-user"),
			},
			{
				path:    "spec",
				message: "username can only be set during resource creation.",
				change:  unset("spec.username"),
			},
			{
				path:    "spec",
				message: "username can only be set during resource creation.",
				before:  unset("spec.username"),
				change:  set("spec.username", "other-user"),
			},
		}),
	},
	"ServiceUserRotation": {
		spec: `
project: my-project
serviceName: my-service
usernames:
  - one
  - two
rotationInterval: 24h
connInfoSecretTarget:
  name: my-secret
`,
		rules: []ruleCase{
			immutable("spec.project", "other-project"),
			immutable("spec.serviceName", "other-service"),
			immutable("spec.connInfoSecretTarget.name", "other-secret"),
			{
				path:    "spec",
				message: "connInfoSecretTarget.name is immutable.",
				change:  set("spec.connInfoSecretTarget.name", "other-secret"),
			},
			{
				path:    "spec",
				message: "connInfoSecretTarget.prefix is immutable.",
				change:  set("spec.connInfoSecretTarget.prefix", "OTHER_"),
			},
			{
				path:    "spec",
				message: "connInfoSecretTarget.name must not be empty.",
				on:      onCreate,
				change:  set("spec.connInfoSecretTarget.name", ""),
			},
			{
				path:    "spec.rotationInterval",
				message: "rotationInterval must be at least 1h.",
				on:      onCreate,
				change:  set("spec.rotationInterval", "30m"),
			},
			{
				path:    "spec.usernames",
				message: "usernames is immutable.",
				change:  set("spec.usernames", []any{"one", "three"}),
			},
			{
				path:    "spec.usernames",
				message: "usernames must contain exactly two users.",
				on:      onCreate,
				change:  set("spec.usernames", []any{"one"}),
			},
			{
				path:    "spec.usernames",
				message: "usernames must be unique.",
				on:      onCreate,
				change:  set("spec.usernames", []any{"one", "one"}),
			},
			{
				path:    "spec.usernames",
				message: "avnadmin cannot be managed by ServiceUserRotation.",
				on:      onCreate,
				change:  set("spec.usernames", []any{"one", "avnadmin"}),
			},
		},
	},
	"UpgradePipelineStep": {
		spec: `
organizationId: my-organization
sourceProjectName: my-project
sourceServiceName: my-service
destinationProjectName: my-project
destinationServiceName: my-destination
`,
		rules: []ruleCase{
			immutable("spec.organizationId", "other-organization"),
			immutable("spec.sourceProjectName", "other-project"),
			immutable("spec.sourceServiceName", "other-service"),
			immutable("spec.destinationProjectName", "other-project"),
			immutable("spec.destinationServiceName", "other-service"),
		},
	},
	"Valkey": {
		spec: `
project: my-project
plan: business-4
serviceIntegrations:
  - integrationType: read_replica
    sourceServiceName: my-source
connInfoSecretTarget:
  name: my-secret
connInfoSecretTargetDisabled: false
userConfig:
  project_to_fork_from: my-project
  service_to_fork_from: my-service
`,
		rules: slices.Concat(serviceRules, connInfoSecretRules, []ruleCase{
			immutable("spec.userConfig.project_to_fork_from", "other-project"),
			immutable("spec.userConfig.service_to_fork_from", "other-service"),
		}),
	},
}
