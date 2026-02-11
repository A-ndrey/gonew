package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

//go:embed default/config.yaml
var defaultConfig []byte

const HomePath = ".config/gonew/config.yaml"

type Common struct {
	Add       bool `yaml:"add"`
	UserInput bool `yaml:"userInput"`
}

func (c *Common) Done() {
	c.UserInput = false
}

func (c *Common) Exclude() {
	c.Add = false
}

func (c *Common) Interactive() bool {
	return c.Add && c.UserInput
}

type Config struct {
	Gitignore Gitignore `yaml:"gitignore"`
	License   License   `yaml:"license"`
	Linter    Linter    `yaml:"linter"`
	Layout    Layout    `yaml:"layout"`
	BuildTool BuildTool `yaml:"buildTool"`
}

type Gitignore struct {
	Common `yaml:",inline"`
	Types  []string `yaml:"types,flow"`
}

type License struct {
	Common   `yaml:",inline"`
	Fullname string `yaml:"fullname"`
	Kind     string `yaml:"kind"`
}

type Linter struct {
	Common `yaml:",inline"`
}

type Layout struct {
	Common `yaml:",inline"`
	Kind   string `yaml:"kind"`
}

type BuildTool struct {
	Common `yaml:",inline"`
	Kind   string `yaml:"kind"`
}

func (c *Config) Write(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "# If you want to use this config as default, save it to $HOME/%s\n", HomePath); err != nil {
		return err
	}

	return yaml.NewEncoder(w).Encode(c)
}

func Parse(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return parse(file)
}

func Default() (*Config, error) {
	return parse(bytes.NewReader(defaultConfig))
}

func parse(r io.Reader) (*Config, error) {
	var config Config
	if err := yaml.NewDecoder(r).Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
