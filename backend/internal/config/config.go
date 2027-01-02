package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Config contains all application configuration loaded from
// environment variables and validated during startup.
type Config struct {
	Tepu   Tepu   `envconfig:"TEPU"`
	AWS    AWS    `envconfig:"AWS"`
	Server Server `envconfig:"Server"`
}

// Server contains configuration for the HTTP server.
type Server struct {
	Env  string `envconfig:"ENV" default:"development" validate:"required,oneof=development staging production"`
	Port int    `envconfig:"PORT" default:"8081" validate:"min=1,max=65535"`
}

// Targets accepted in TEPU_TARGET.
const (
	TargetFloci = "floci"
	TargetAWS   = "aws"
)

// Tepu contains configuration of Tepu itself.
type Tepu struct {
	// Target says where the resources are created. Real AWS is never the default.
	Target string `envconfig:"TARGET" default:"floci" validate:"oneof=floci aws"`
}

// AWS contains configuration for AWS services.
type AWS struct {
	EndpointUrl string `envconfig:"ENDPOINT_URL"`
}

var (
	cfg  *Config
	once sync.Once
	err  error
)

// Load loads application configuration once and returns the same
// instance for all subsequent calls.
//
// Configuration is loaded from environment variables, validated,
// and cached using sync.Once.
func Load() (*Config, error) {
	once.Do(func() {
		cfg, err = loadConfig()
	})

	return cfg, err
}

// loadConfig performs the actual configuration loading and validation.
func loadConfig() (*Config, error) {
	var c Config

	loadDotEnvFiles()

	if err := envconfig.Process("", &c); err != nil {
		return nil, fmt.Errorf("error loading config: %w", err)
	}

	if err := validateConfig(&c); err != nil {
		return nil, fmt.Errorf("error validating config: %w", err)
	}

	if err := validateEndpoint(c.Tepu.Target, c.AWS.EndpointUrl); err != nil {
		return nil, fmt.Errorf("error validating AWS_ENDPOINT_URL: %w", err)
	}

	slog.Info("config loaded", "env", c.Server.Env, "target", c.Tepu.Target)

	return &c, nil
}

// validateEndpoint returns an error if the endpoint contradicts the target,
// so the backend reaches real AWS only when TEPU_TARGET=aws asks for it.
func validateEndpoint(target, endpoint string) error {
	if target == TargetAWS {
		if endpoint != "" {
			return fmt.Errorf("must not be set when TEPU_TARGET=aws, got %q", endpoint)
		}
		return nil
	}
	return validateLocalEndpoint(endpoint)
}

// validateLocalEndpoint returns an error unless endpoint is an HTTP(S)
// URL on this machine.
func validateLocalEndpoint(endpoint string) error {
	if endpoint == "" {
		return errors.New("endpoint is missing")
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("scheme must be http or https, got %q", u.Scheme)
	}

	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return nil
	default:
		return fmt.Errorf("host must be localhost, 127.0.0.1 or ::1, got %q", u.Hostname())
	}
}

// loadDotEnvFiles loads configuration files for local development.
//
// Loading order:
//   - .env.<environment>
//   - .env
//
// godotenv never replaces a variable that is already set, so system
// variables win over .env.<environment>, which wins over .env.
//
// In production, only system environment variables are used.
func loadDotEnvFiles() {
	env := os.Getenv("SERVER_ENV")
	if env == "" {
		env = "development"
	}

	baseDir := os.Getenv("CONFIG_DIR")
	if baseDir == "" {
		wd, err := os.Getwd()
		if err == nil {
			baseDir = wd
		} else {
			baseDir = "."
		}
	}

	if env == "production" {
		return
	}

	loadEnvFile(filepath.Join(baseDir, ".env."+env))
	loadEnvFile(filepath.Join(baseDir, ".env"))
}

// loadEnvFile loads a single .env file if it exists.
func loadEnvFile(filename string) {
	err := godotenv.Load(filename)
	if err == nil {
		return
	}

	if os.IsNotExist(err) {
		slog.Debug("config file not found", "filename", filename)
	} else {
		slog.Error("error loading config file",
			"filename", filename,
			"error", err,
		)
	}
}

var (
	validate     *validator.Validate
	validateOnce sync.Once
)

// getValidator lazily initializes the validator instance.
func getValidator() *validator.Validate {
	validateOnce.Do(func() {
		validate = validator.New()
	})

	return validate
}

// validateConfig validates all configuration structs using
// the tags defined on the fields.
func validateConfig(cfg *Config) error {
	err := getValidator().Struct(cfg)
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return fmt.Errorf("unexpected validation error: %w", err)
	}

	var errs []string

	for _, fe := range ve {
		errs = append(
			errs,
			fmt.Sprintf(
				"field '%s' with value '%v' failed on rule '%s'",
				fe.Namespace(),
				fe.Value(),
				fe.Tag(),
			),
		)
	}

	return fmt.Errorf("validation errors: %v", errs)
}
