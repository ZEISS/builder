package configs

import "os"

var DefaultConfig = New()

// Flags contains the command line flags.
type Flags struct {
	// Addr is the address to listen on.
	Addr string `envconfig:"BUILDER_ADDR" default:":3000"`
	// Environment is the environment to run in.
	Environment string `envconfig:"BUILDER_ENVIRONMENT" default:""`
	// Domain is the domain name for the builder.
	Domain string `envconfig:"BUILDER_DOMAIN" default:""`
	// ApiURL is the URL for the builder API.
	ApiURL string `envconfig:"BUILDER_API_URL" default:""`
	// DexFlags contains the flags for the Dex authentication provider.
	DexFlags DexFlags
	// PostgresFlags contains the flags for the PostgreSQL database.
	PostgresFlags PostgresFlags
	// AzureBlobFlags contains the flags for the Azure Blob storage.
	AzureBlobFlags AzureBlobFlags
	// AuthFlags contains the flags for authentication.
	AuthFlags AuthFlags
}

// AuthFlags contains the flags for authentication.
type AuthFlags struct {
	// Enabled is a flag to enable authentication.
	Enabled bool `envconfig:"BUILDER_AUTH_ENABLED" default:"true"`
	// OIDCIssuer is the OIDC issuer URL.
	OIDCIssuer string `envconfig:"BUILDER_OIDC_ISSUER" default:""`
	// OIDCAudience is the OIDC audience.
	OIDCAudience string `envconfig:"BUILDER_OIDC_AUDIENCE" default:""`
	// CookieSecure sets the Secure attribute on session cookies (requires HTTPS).
	CookieSecure bool `envconfig:"BUILDER_COOKIE_SECURE" default:"false"`
}

// PostgresFlags contains the flags for the PostgreSQL database.
type PostgresFlags struct {
	// Enabled is a flag to enable PostgreSQL.
	Enabled bool `envconfig:"BUILDER_POSTGRES_ENABLED" default:"true"`
	// Host is the host of the PostgreSQL database.
	Host string `envconfig:"BUILDER_POSTGRES_HOST" default:""`
	// Port is the port of the PostgreSQL database.
	Port int `envconfig:"BUILDER_POSTGRES_PORT" default:""`
	// Database is the name of the PostgreSQL database.
	Database string `envconfig:"BUILDER_POSTGRES_DATABASE" default:""`
	// User is the username for the PostgreSQL database.
	User string `envconfig:"BUILDER_POSTGRES_USER" default:""`
	// Password is the password for the PostgreSQL database.
	Password string `envconfig:"BUILDER_POSTGRES_PASSWORD" default:""`
	// SSLMode is the SSL mode for the PostgreSQL database.
	SSLMode string `envconfig:"BUILDER_POSTGRES_SSL_MODE" default:""`
}

// AzureBlobFlags contains the flags for the Azure Blob storage.
type AzureBlobFlags struct {
	// AccountName is the name of the Azure Blob storage account.
	AccountName string `envconfig:"BUILDER_AZURE_BLOB_ACCOUNT_NAME" default:""`
	// ContainerName is the name of the Azure Blob storage container.
	ContainerName string `envconfig:"BUILDER_AZURE_BLOB_CONTAINER_NAME" default:""`
	// Endpoint is the endpoint for the Azure Blob storage.
	Endpoint string `envconfig:"BUILDER_AZURE_BLOB_ENDPOINT" default:""`
	// CredentialsAccount is the account name for the Azure Blob storage credentials.
	CredentialsAccount string `envconfig:"BUILDER_AZURE_BLOB_CREDENTIALS_ACCOUNT" default:""`
	// CredentialsKey is the key for the Azure Blob storage credentials.
	CredentialsKey string `envconfig:"BUILDER_AZURE_BLOB_CREDENTIALS_KEY" default:""`
}

// DexFlags contains the flags for the Dex authentication provider.
type DexFlags struct {
	// Enabled is a flag to enable the Dex authentication provider.
	Enabled bool `envconfig:"BUILDER_DEX_ENABLED" default:"true"`
	// URL is the URL of the Dex authentication provider.
	URL string `envconfig:"BUILDER_DEX_URL" default:""`
	// ClientID is the client ID for the Dex authentication provider.
	ClientID string `envconfig:"BUILDER_DEX_CLIENT_ID" default:""`
	// ClientSecret is the client secret for the Dex authentication provider.
	ClientSecret string `envconfig:"BUILDER_DEX_CLIENT_SECRET" default:""`
	// CallbackURL is the callback URL for the Dex authentication provider.
	CallbackURL string `envconfig:"BUILDER_DEX_CALLBACK_URL" default:""`
	// LoginURL is the login URL for the Dex authentication provider.
	LoginURL string `envconfig:"BUILDER_DEX_LOGIN_URL" default:""`
}

// NewFlags returns a new instance of Flags.
func NewFlags() *Flags {
	return &Flags{
		AuthFlags: AuthFlags{
			Enabled: true,
		},
		PostgresFlags: PostgresFlags{
			Enabled:  true,
			Host:     "localhost",
			Port:     5432,
			Database: "default",
			SSLMode:  "disable",
		},
	}
}

// New returns a new instance of Config.
func New() *Config {
	return &Config{
		Flags: NewFlags(),
	}
}

// Config contains the configuration.
type Config struct {
	Flags *Flags
}

// Cwd returns the current working directory.
func (c *Config) Cwd() (string, error) {
	return os.Getwd()
}
