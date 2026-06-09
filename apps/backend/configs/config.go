package configs

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Android  AndroidConfig
	Storage  StorageConfig
}

type ServerConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Env             string `mapstructure:"env"`
	AllowedOrigins  string `mapstructure:"allowed_origins"`
	ShutdownTimeout int    `mapstructure:"shutdown_timeout_seconds"`
}

type DatabaseConfig struct {
	Path string `mapstructure:"path"`
}

type AndroidConfig struct {
	SDKRoot      string `mapstructure:"sdk_root"`
	AVDHome      string `mapstructure:"avd_home"`
	EmulatorPort int    `mapstructure:"emulator_base_port"`
	ADBPath      string `mapstructure:"adb_path"`
}

type StorageConfig struct {
	DataDir       string `mapstructure:"data_dir"`
	UploadsDir    string `mapstructure:"uploads_dir"`
	ScreenshotDir string `mapstructure:"screenshots_dir"`
	RecordingDir  string `mapstructure:"recordings_dir"`
}

func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")
	v.AddConfigPath("../../configs")

	// Defaults
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.env", "development")
	v.SetDefault("server.allowed_origins", "http://localhost:3000")
	v.SetDefault("server.shutdown_timeout_seconds", 15)

	v.SetDefault("database.path", "../../data/android-lab.db")

	v.SetDefault("android.emulator_base_port", 5554)
	v.SetDefault("android.sdk_root", "")
	v.SetDefault("android.avd_home", "")
	v.SetDefault("android.adb_path", "adb")

	v.SetDefault("storage.data_dir", "../../data")
	v.SetDefault("storage.uploads_dir", "../../data/uploads")
	v.SetDefault("storage.screenshots_dir", "../../data/screenshots")
	v.SetDefault("storage.recordings_dir", "../../data/recordings")

	// Allow overrides via env vars: ANDROIDLAB_SERVER_PORT etc.
	v.SetEnvPrefix("ANDROIDLAB")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config file: %w", err)
		}
		// No config file is fine – use defaults + env vars
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshalling config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}
