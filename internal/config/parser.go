package config

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/go-playground/validator/v10"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	yamlmarshaller "gopkg.in/yaml.v3"
)

var conf = koanf.Conf{
	Delim:       ".",
	StrictMerge: true,
}

const DashDir = "glab-dash"

const RepoConfigFileName = ".glab-dash.yml"

const ConfigYmlFileName = "config.yml"

// TODO: use this
const ConfigYamlFileName = "config.yaml"

const DEFAULT_XDG_CONFIG_DIRNAME = ".config"

var validate *validator.Validate

type configError struct {
	configDir string
	parser    ConfigParser
	err       error
}

type ConfigParser struct {
	k *koanf.Koanf
}

func (parser ConfigParser) getDefaultConfig() Config {
	return Config{
		Auth: AuthConfig{
			Type:   "personal_access_token",
			Secret: "env://GITLAB_TOKEN",
		},
		Defaults: DefaultsConfig{
			RefreshIntervalSeconds: 60,
			Preview: PreviewConfig{
				Position: "right",
				Width:    50,
			},
			Limit: 20,
		},
		Sections: []SectionConfig{
			{
				Title:    "My MRs",
				Type:     SectionTypeMergeRequests,
				Projects: []string{"mygroup/myproject"},
				Filters: map[string]interface{}{
					"state": "opened",
					"scope": "created_by_me",
				},
			},
		},
		Views: []ViewConfig{
			{
				Name:     "Default",
				Sections: []string{"My MRs"},
			},
		},
	}
}

func (parser ConfigParser) getDefaultConfigYamlContents() (string, error) {
	defaultConfig := parser.getDefaultConfig()
	log.Debug("loading default config yaml contents")

	b, err := yamlmarshaller.Marshal(defaultConfig)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (e configError) Error() string {
	content, err := e.parser.getDefaultConfigYamlContents()
	if err != nil {
		return fmt.Sprintf("encountered error while trying to generate default config yaml contents: %v", err)
	}
	return fmt.Sprintf(
		`Couldn't find a config.yml or a config.yaml configuration file.
Create one under: %s

Example of a config.yml file:
%s

For more info, go to https://github.com/hawkrives/glab-dash
press q to exit.

Original error: %v`,
		path.Join(e.configDir, DashDir, ConfigYmlFileName),
		content,
		e.err,
	)
}

func (parser ConfigParser) writeDefaultConfigContents(
	newConfigFile *os.File,
) error {
	content, err := parser.getDefaultConfigYamlContents()
	if err != nil {
		return err
	}
	_, err = newConfigFile.WriteString(content)
	if err != nil {
		return err
	}

	return nil
}

func (parser ConfigParser) createConfigFileIfMissing(
	configFilePath string,
) error {
	if _, err := os.Stat(configFilePath); os.IsNotExist(err) {
		log.Info("default config doesn't exist - writing", "path", configFilePath, "err", err)

		newConfigFile, err := os.OpenFile(
			configFilePath,
			os.O_RDWR|os.O_CREATE|os.O_EXCL,
			0o666,
		)
		if err != nil {
			return err
		}

		defer newConfigFile.Close()
		return parser.writeDefaultConfigContents(newConfigFile)
	}

	return nil
}

func (parser ConfigParser) getGlobalConfigPathOrCreateIfMissing() (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(homeDir, DEFAULT_XDG_CONFIG_DIRNAME)
	}

	configFilePath := filepath.Join(configDir, DashDir, ConfigYmlFileName)
	log.Debug("using global config path", "path", configFilePath)

	// Ensure directory exists before attempting to create file
	configDir = filepath.Dir(configFilePath)
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		if err = os.MkdirAll(configDir, os.ModePerm); err != nil {
			return "", configError{
				parser:    parser,
				configDir: configDir,
				err:       err,
			}
		}
	}

	if err := parser.createConfigFileIfMissing(configFilePath); err != nil {
		return "", configError{parser: parser, configDir: configDir, err: err}
	}

	return configFilePath, nil
}

func (parser ConfigParser) getProvidedConfigPath(location Location) string {
	var userProvidedCfgPath string
	// First try the provided --config flag
	if location.ConfigFlag != "" {
		userProvidedCfgPath = location.ConfigFlag
	} else if cfg := os.Getenv("GLAB_DASH_CONFIG"); cfg != "" {
		// then try the GLAB_DASH_CONFIG env var
		userProvidedCfgPath = cfg
	} else if location.RepoPath != "" {
		// Then try to see if we're currently in a git repo
		basename := location.RepoPath + "/." + DashDir
		repoConfigYml := basename + ".yml"
		repoConfigYaml := basename + ".yaml"
		if _, err := os.Stat(repoConfigYml); err == nil {
			userProvidedCfgPath = repoConfigYml
		} else if _, err := os.Stat(repoConfigYaml); err == nil {
			userProvidedCfgPath = repoConfigYaml
		}
	}

	return userProvidedCfgPath
}

func (parser ConfigParser) loadGlobalConfig(globalCfgPath string) error {
	return parser.k.Load(file.Provider(globalCfgPath), yaml.Parser())
}

func (parser ConfigParser) mergeConfigs(globalCfgPath, userProvidedCfgPath string) (Config, error) {
	if err := parser.loadGlobalConfig(globalCfgPath); err != nil {
		return Config{}, parsingError{err: err, path: globalCfgPath}
	}
	log.Debug("Loaded global config", "path", globalCfgPath)
	if err := parser.k.Load(file.Provider(userProvidedCfgPath), yaml.Parser()); err != nil {
		return Config{}, parsingError{err: err, path: userProvidedCfgPath}
	}
	log.Debug("Loaded user provided config", "path", userProvidedCfgPath)

	return parser.unmarshalConfigWithDefaults()
}

type parsingError struct {
	path string
	err  error
}

func (e parsingError) Error() string {
	return fmt.Sprintf("failed parsing config at path %s with error %v", e.path, e.err)
}

func initParser() ConfigParser {
	validate = validator.New()

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.Split(fld.Tag.Get("yaml"), ",")[0]
		if name == "-" {
			return ""
		}
		return name
	})

	return ConfigParser{
		k: koanf.NewWithConf(conf),
	}
}

type Location struct {
	RepoPath   string // path if inside a git repo
	ConfigFlag string // Config passed with explicit --config flag
}

func ParseConfig(location Location) (Config, error) {
	log.Debug("config.ParseConfig", "location", location)
	parser := initParser()

	var config Config
	var err error

	globalCfgPath, err := parser.getGlobalConfigPathOrCreateIfMissing()
	if err != nil {
		return config, parsingError{path: globalCfgPath, err: err}
	}

	userProvidedCfgPath := parser.getProvidedConfigPath(location)
	if userProvidedCfgPath != "" {
		mergedCfg, err := parser.mergeConfigs(globalCfgPath, userProvidedCfgPath)
		if err != nil {
			return Config{}, err
		}
		return mergedCfg, nil
	}

	if err = parser.loadGlobalConfig(globalCfgPath); err != nil {
		log.Error("failed loading global config", "err", err)
		return Config{}, parsingError{path: globalCfgPath, err: err}
	}

	return parser.unmarshalConfigWithDefaults()
}

func (parser ConfigParser) unmarshalConfigWithDefaults() (Config, error) {
	cfg := parser.getDefaultConfig()
	err := parser.k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{Tag: "yaml"})
	if err != nil {
		return Config{}, err
	}

	err = validate.Struct(cfg)
	return cfg, err
}
