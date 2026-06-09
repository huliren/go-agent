package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppName string
	Version string
	Env     string
	Model   string
}

func Default() Config {
	return Config{
		AppName: "go-agent",
		Version: "0.1.0",
		Env:     "local",
		Model:   "gpt-4.1-mini",
	}
}

func Load(path string) (Config, error) {
	cfg := Default()

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return Config{}, fmt.Errorf("打开配置文件失败: %w", err)
	}
	defer file.Close()

	values := map[string]string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
	}

	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("读取配置文件失败: %w", err)
	}

	if value := values["app_name"]; value != "" {
		cfg.AppName = value
	}
	if value := values["version"]; value != "" {
		cfg.Version = value
	}
	if value := values["env"]; value != "" {
		cfg.Env = value
	}
	if value := values["model"]; value != "" {
		cfg.Model = value
	}

	return cfg, nil
}
