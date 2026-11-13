package internal

import (
	"context"
	"errors"
	"os"

	osc "github.com/outscale/osc-sdk-go/v2"
)

// Default names of the environment variables holding the API keys, the same as
// the official Outscale tooling (osc-cli, terraform-provider-outscale).
const (
	DefaultAccessKeyEnv = "OSC_ACCESS_KEY"
	DefaultSecretKeyEnv = "OSC_SECRET_KEY"
	DefaultRegion       = "eu-west-2"
)

// Target is one Outscale account to audit in one region (the equivalent of
// yatas-aws's AWS_Account). Targets are read from `.yatas.yml` by UnmarshalConfig.
//
// API keys are never read from `.yatas.yml`: the config only names the
// environment variables holding them, so the file can be committed. This also
// lets one run audit several accounts (prod / preprod / dev) with distinct keys.
type Target struct {
	Name         string `yaml:"name"`                     // Name of the target, shown in the reports
	Region       string `yaml:"region,omitempty"`         // e.g. eu-west-2, cloudgouv-eu-west-1 (default eu-west-2)
	AccessKeyEnv string `yaml:"access_key_env,omitempty"` // Env var holding the access key (default OSC_ACCESS_KEY)
	SecretKeyEnv string `yaml:"secret_key_env,omitempty"` // Env var holding the secret key (default OSC_SECRET_KEY)
}

// Session holds the API client shared by every getter of a target. It is built
// once by initSession in main.go.
type Session struct {
	Target Target
	Client *osc.APIClient
	// Auth is the request context carrying the AWS-v4 signing keys and the region.
	// Every API call takes it: client.VolumeApi.ReadVolumes(s.Auth).
	Auth context.Context
	// AuthErr is set when the session could not be built (missing keys...). Getters
	// report it as an error instead of silently returning empty (compliant) data.
	AuthErr error
}

// ErrNoSession is returned by getters when the session was never initialised.
var ErrNoSession = errors.New("no Outscale API session available")

// Valid reports whether getters can use the session.
func (s Session) Valid() error {
	if s.AuthErr != nil {
		return s.AuthErr
	}
	if s.Client == nil || s.Auth == nil {
		return ErrNoSession
	}
	return nil
}

// NewSession builds the API client of a target. A missing key is kept in the
// session (AuthErr) so every check then reports it as FAIL.
func NewSession(t Target) Session {
	accessEnv, secretEnv := t.AccessKeyEnv, t.SecretKeyEnv
	if accessEnv == "" {
		accessEnv = DefaultAccessKeyEnv
	}
	if secretEnv == "" {
		secretEnv = DefaultSecretKeyEnv
	}
	access, secret := os.Getenv(accessEnv), os.Getenv(secretEnv)
	if access == "" || secret == "" {
		return Session{Target: t, AuthErr: errors.New("missing Outscale API keys: set " + accessEnv + " and " + secretEnv)}
	}

	ctx := context.WithValue(context.Background(), osc.ContextAWSv4, osc.AWSv4{AccessKey: access, SecretKey: secret})
	ctx = context.WithValue(ctx, osc.ContextServerVariables, map[string]string{"region": t.Region})
	return Session{Target: t, Client: osc.NewAPIClient(osc.NewConfiguration()), Auth: ctx}
}
