// Package dockercfg builds and parses the payload stored under the
// ".dockerconfigjson" key of a kubernetes.io/dockerconfigjson Secret.
//
// It depends only on the standard library; it does not talk to a
// Kubernetes API server. Use Encode to produce the base64 value that
// goes into a Secret's data, and Decode to read one back.
package dockercfg

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// Auth holds the credentials for a single registry, matching the entry
// format Docker and Kubernetes expect under "auths".
type Auth struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Email    string `json:"email,omitempty"`
	// Auth is base64(username + ":" + password). It is populated
	// automatically by New/Add and by Docker tooling.
	Auth string `json:"auth,omitempty"`
}

// Config is the top-level dockerconfigjson document.
type Config struct {
	Auths map[string]Auth `json:"auths"`
}

// New returns a Config containing a single registry credential.
func New(registry, username, password, email string) *Config {
	c := &Config{Auths: map[string]Auth{}}
	c.Add(registry, username, password, email)
	return c
}

// Add inserts or replaces the credential for registry. It computes the
// "auth" field from username and password.
func (c *Config) Add(registry, username, password, email string) {
	if c.Auths == nil {
		c.Auths = map[string]Auth{}
	}
	c.Auths[registry] = Auth{
		Username: username,
		Password: password,
		Email:    email,
		Auth:     base64.StdEncoding.EncodeToString([]byte(username + ":" + password)),
	}
}

// JSON returns the marshaled dockerconfigjson document. This is the raw
// content; for the Secret data value use Encode.
func (c *Config) JSON() ([]byte, error) {
	return json.Marshal(c)
}

// Encode returns the base64-encoded JSON suitable for the
// ".dockerconfigjson" key of a Secret's data map.
func (c *Config) Encode() (string, error) {
	b, err := c.JSON()
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// Decode parses a base64-encoded dockerconfigjson value (the form stored
// in a Secret's data) back into a Config.
func Decode(encoded string) (*Config, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("dockercfg: base64 decode: %w", err)
	}
	return Parse(raw)
}

// Parse unmarshals a raw dockerconfigjson document into a Config.
func Parse(raw []byte) (*Config, error) {
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("dockercfg: json unmarshal: %w", err)
	}
	return &c, nil
}
