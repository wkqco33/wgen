package cli

import "github.com/wkqco33/wgen/config"

// loadConfig resolves the config path and applies environment overrides,
// normalization, and validation in one place.
func loadConfig(env *Env) (config.Config, error) {
	return loadConfigWith(env, nil)
}

// loadConfigWith applies apply after environment overrides and before validation,
// so explicit CLI flags take precedence over config and environment values.
func loadConfigWith(env *Env, apply func(*config.Config)) (config.Config, error) {
	path, err := config.ResolvePathWithWarn(env.ConfigPath, env.notice)
	if err != nil {
		return config.Config{}, err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return config.Config{}, err
	}
	config.ApplyEnvWithWarn(&cfg, env.notice)
	if apply != nil {
		apply(&cfg)
	}
	config.Normalize(&cfg)
	if err := config.Validate(cfg); err != nil {
		return config.Config{}, err
	}
	return cfg, nil
}
