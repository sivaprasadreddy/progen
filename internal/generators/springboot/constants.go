package springboot

const srcMainJavaPath = "src/main/java/"
const srcMainResourcesPath = "src/main/resources/"
const srcTestJavaPath = "src/test/java/"
const srcTestResourcesPath = "src/test/resources/"
const ProjectConfigFile = ".progen.json"

// Frontend determines the kind of UI generated alongside the Spring Boot backend.
// FrontendNone generates a REST API only.
type Frontend string

const (
	FrontendNone      Frontend = "None"
	FrontendThymeleaf Frontend = "Thymeleaf"
	FrontendJTE       Frontend = "JTE"
	FrontendAngular   Frontend = "Angular"
	FrontendReact     Frontend = "React"
	FrontendVue       Frontend = "Vue"
)

func (f Frontend) String() string {
	return string(f)
}

func (f Frontend) IsValid() bool {
	switch f {
	case FrontendNone, FrontendThymeleaf, FrontendJTE, FrontendAngular, FrontendReact, FrontendVue:
		return true
	default:
		return false
	}
}

type BuildTool string

const (
	Maven  BuildTool = "Maven"
	Gradle BuildTool = "Gradle"
)

func (s BuildTool) String() string {
	return string(s)
}

func (s BuildTool) IsValid() bool {
	switch s {
	case Maven, Gradle:
		return true
	default:
		return false
	}
}

type DatabaseType string

type PersistenceType string

const (
	SpringDataJPA    PersistenceType = "Spring Data JPA"
	SpringJdbcClient PersistenceType = "Spring JdbcClient"
	SpringJOOQ       PersistenceType = "jOOQ"
)

func (p PersistenceType) String() string { return string(p) }

func (p PersistenceType) IsValid() bool {
	return p == SpringDataJPA || p == SpringJdbcClient || p == SpringJOOQ
}

const (
	PostgreSQL DatabaseType = "PostgreSQL"
	MySQL      DatabaseType = "MySQL"
	MariaDB    DatabaseType = "MariaDB"
)

func (s DatabaseType) String() string {
	return string(s)
}

func (s DatabaseType) IsValid() bool {
	switch s {
	case PostgreSQL, MySQL, MariaDB:
		return true
	default:
		return false
	}
}

type DbMigrationTool string

const (
	Flyway    DbMigrationTool = "Flyway"
	Liquibase DbMigrationTool = "Liquibase"
)

func (s DbMigrationTool) String() string {
	return string(s)
}

func (s DbMigrationTool) IsValid() bool {
	switch s {
	case Flyway, Liquibase:
		return true
	default:
		return false
	}
}

// TaskRunner determines the tool used to run common project tasks.
// Mise (the default) generates mise.toml, which installs the SDKs and defines the tasks.
// Taskfile generates Taskfile.yml along with .sdkmanrc for installing SDKs.
type TaskRunner string

const (
	TaskRunnerTaskfile TaskRunner = "Taskfile"
	TaskRunnerMise     TaskRunner = "Mise"
)

func (t TaskRunner) String() string {
	return string(t)
}

func (t TaskRunner) IsValid() bool {
	switch t {
	case TaskRunnerTaskfile, TaskRunnerMise:
		return true
	default:
		return false
	}
}

const FeatureSpringCloudAWSSupport = "Spring Cloud AWS"
const FeatureHTMXSupport = "HTMX"
const FeatureShadleafSupport = "Shadleaf"
const FeatureEmailSupport = "Email"
const FeatureRabbitMQSupport = "RabbitMQ"
const FeatureRedisCachingSupport = "Redis Caching"
const FeatureOpenTelemetrySupport = "OpenTelemetry"
const FeatureAxelixSupport = "Axelix"
const FeatureK8sSupport = "Kubernetes Manifests"

// AIModelProvider identifies a Spring AI chat model provider.
// The value matches the provider name used by the spring.ai.model.chat property.
type AIModelProvider string

const (
	AIModelOllama    AIModelProvider = "ollama"
	AIModelOpenAI    AIModelProvider = "openai"
	AIModelAnthropic AIModelProvider = "anthropic"
)

// allAIModelProviders lists the supported providers in their canonical order.
// The first selected provider in this order becomes the default active chat model.
var allAIModelProviders = []AIModelProvider{AIModelOllama, AIModelOpenAI, AIModelAnthropic}

func (p AIModelProvider) String() string {
	return string(p)
}

// Label returns the human-readable provider name shown in prompts.
func (p AIModelProvider) Label() string {
	switch p {
	case AIModelOllama:
		return "Ollama"
	case AIModelOpenAI:
		return "OpenAI"
	case AIModelAnthropic:
		return "Anthropic"
	default:
		return string(p)
	}
}

func (p AIModelProvider) IsValid() bool {
	switch p {
	case AIModelOllama, AIModelOpenAI, AIModelAnthropic:
		return true
	default:
		return false
	}
}
