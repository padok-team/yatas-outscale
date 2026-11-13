package internal

import (
	"github.com/padok-team/yatas-outscale/logger"
	"github.com/padok-team/yatas/plugins/commons"
)

// UnmarshalConfig decodes the plugin configuration YATAS reads from `.yatas.yml`
// into the list of accounts to audit.
//
// YATAS hands every plugin's config to every plugin, so we first pick the block
// whose `pluginName` matches ours, then turn each entry under `accounts` into a
// Target.
func UnmarshalConfig(c *commons.Config) ([]Target, error) {
	var targets []Target

	var pluginConfig map[string]interface{}
	for _, config := range c.PluginConfig {
		if config["pluginName"] == PluginName {
			pluginConfig = config
		}
	}
	if pluginConfig == nil {
		logger.Logger.Error("No configuration found for plugin", "plugin", PluginName)
		return targets, nil
	}

	accounts, ok := pluginConfig["accounts"].([]interface{})
	if !ok {
		logger.Logger.Error("No `accounts` list found in plugin config")
		return targets, nil
	}

	for _, entry := range accounts {
		fields, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}

		var target Target
		for key, value := range fields {
			switch key {
			case "name":
				target.Name, _ = value.(string)
			case "region":
				target.Region, _ = value.(string)
			case "access_key_env":
				target.AccessKeyEnv, _ = value.(string)
			case "secret_key_env":
				target.SecretKeyEnv, _ = value.(string)
			case "access_key", "secret_key":
				logger.Logger.Error("API keys must not be written in .yatas.yml: use access_key_env / secret_key_env", "field", key)
			default:
				logger.Logger.Warn("Unknown field in target config", "field", key)
			}
		}
		if target.Region == "" {
			target.Region = DefaultRegion
		}
		if target.Name == "" {
			target.Name = target.Region
		}
		targets = append(targets, target)
	}

	logger.Logger.Debug("Targets to audit", "targets", targets)
	return targets, nil
}
