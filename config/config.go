package config

import (
	"github.com/pkg/errors"
	"github.com/spf13/viper"
	"strings"
)

//
// Config interface to wrap external configuration object
//
type Config interface {
	GetString(key string) string
	GetStringSlice(key string) []string
	GetStringMapString(key string) map[string]string
	GetInt(key string) int
	GetBool(key string) bool
	GetFloat64(key string) float64
	IsSet(key string) bool
}

//
// NewConfig initializes a configuration object
// - if confDir is non-nil searches there and loads a "config.yml"
// - sets configuration to read from environment variables automatically
//
func NewConfig(confDir *string) (Config, error) {
	v := viper.New()
	if v == nil {
		return &conf{}, errors.New("Error initializing internal config")
	}
	if confDir != nil {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(*confDir)
		if err := v.ReadInConfig(); err != nil {
			return &conf{}, errors.Wrapf(err, "problem reading config from [%s]", *confDir)
		}
	}
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	return &conf{v}, nil
}

type conf struct {
	v *viper.Viper
}

// GetString returns the value associated with the key as a string.
func (c *conf) GetString(key string) string {
	return c.v.GetString(key)
}

// GetFloat returns the value associated with the key as a float.
func (c *conf) GetFloat64(key string) float64 {
	return c.v.GetFloat64(key)
}

// GetInt returns the value associated with the key as an integer.
func (c *conf) GetInt(key string) int {
	return c.v.GetInt(key)
}

// GetBool returns the value associated with the key as a boolean.
func (c *conf) GetBool(key string) bool {
	return c.v.GetBool(key)
}

// GetStringMapString returns the value associated with the key as a map of strings.
func (c *conf) GetStringMapString(key string) map[string]string {
	return c.v.GetStringMapString(key)
}

// GetStringSlice returns the value associated with the key as a slice of strings.
func (c *conf) GetStringSlice(key string) []string {
	return c.v.GetStringSlice(key)
}

// IsSet checks to see if the key has been set in any of the data locations.
// IsSet is case-insensitive for a key.
func (c *conf) IsSet(key string) bool {
	return c.v.IsSet(key)
}

// StringList returns the list configured under key. A YAML list is used as is;
// a comma separated string (as set through an environment variable) is split on commas.
func StringList(c Config, key string) []string {
	values := c.GetStringSlice(key)
	if s := c.GetString(key); s != "" {
		values = strings.Split(s, ",")
	}
	var out []string
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// AllowedServiceAccounts returns the service accounts a run may use: the
// configured EKS and EMR default service accounts plus `allowed_service_accounts`.
func AllowedServiceAccounts(c Config) []string {
	allowed := StringList(c, "allowed_service_accounts")
	for _, key := range []string{"eks_default_service_account", "emr_default_service_account"} {
		if sa := c.GetString(key); sa != "" {
			allowed = append(allowed, sa)
		}
	}
	return allowed
}
