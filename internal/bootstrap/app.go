package bootstrap

import "github.com/insukuro/marketplace_v2/config"

func RunApp(configPath string, run func(*config.Config) error) error {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return err
	}
	return run(cfg)
}
