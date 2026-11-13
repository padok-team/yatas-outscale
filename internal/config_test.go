package internal

import (
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/padok-team/yatas-outscale/logger"
	"github.com/padok-team/yatas/plugins/commons"
)

func init() { logger.Logger = hclog.NewNullLogger() }

func TestUnmarshalConfig(t *testing.T) {
	c := &commons.Config{PluginConfig: []map[string]interface{}{
		{"pluginName": "aws", "accounts": []interface{}{map[string]interface{}{"name": "ignored"}}},
		{"pluginName": "outscale", "accounts": []interface{}{
			map[string]interface{}{"name": "prod", "region": "cloudgouv-eu-west-1", "access_key_env": "PROD_AK", "secret_key_env": "PROD_SK"},
			map[string]interface{}{"access_key": "must-not-be-read"},
		}},
	}}
	targets, err := UnmarshalConfig(c)
	if err != nil || len(targets) != 2 {
		t.Fatalf("got %v, %v", targets, err)
	}
	if targets[0] != (Target{Name: "prod", Region: "cloudgouv-eu-west-1", AccessKeyEnv: "PROD_AK", SecretKeyEnv: "PROD_SK"}) {
		t.Errorf("unexpected target %+v", targets[0])
	}
	if targets[1].Region != DefaultRegion || targets[1].Name != DefaultRegion || targets[1].AccessKeyEnv != "" {
		t.Errorf("defaults not applied / inline key read: %+v", targets[1])
	}
}

func TestNewSessionReportsMissingKeys(t *testing.T) {
	t.Setenv("NOPE_AK", "")
	t.Setenv("NOPE_SK", "")
	s := NewSession(Target{Name: "x", Region: DefaultRegion, AccessKeyEnv: "NOPE_AK", SecretKeyEnv: "NOPE_SK"})
	if s.Valid() == nil {
		t.Fatal("a session without keys must be invalid, not silently empty")
	}
	t.Setenv("NOPE_AK", "ak")
	t.Setenv("NOPE_SK", "sk")
	if err := NewSession(Target{Name: "x", Region: DefaultRegion, AccessKeyEnv: "NOPE_AK", SecretKeyEnv: "NOPE_SK"}).Valid(); err != nil {
		t.Fatalf("session with keys must be valid: %v", err)
	}
}
