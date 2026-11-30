package init

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"pclsguserver/internal/config"
)

func GenerateConfigYaml(cfg InitConfig) ([]byte, error) {
	c := buildConfigFromInitConfig(cfg)
	return configToYaml(c)
}

func WriteConfigYaml(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}

func buildConfigFromInitConfig(cfg InitConfig) *config.Config {
	dsn := cfg.SqlitePath
	if cfg.DbDriver == "postgres" {
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			cfg.DbHost, cfg.DbPort, cfg.DbUser, cfg.DbPassword, cfg.DbName)
	}
	if cfg.DbDriver == "mysql" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.DbUser, cfg.DbPassword, cfg.DbHost, cfg.DbPort, cfg.DbName)
	}
	if dsn == "" && cfg.DbDriver == "sqlite" {
		dsn = "./data/meta.db"
	}

	storagePath := cfg.StoragePath
	if storagePath == "" {
		storagePath = "./data"
	}

	return &config.Config{
		Server: config.ServerConfig{
			Port:         8080,
			DataDir:      "./data",
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		DB: config.DBConfig{
			Driver: cfg.DbDriver,
			DSN:    dsn,
		},
		Storage: config.StorageConfig{
			Driver:     cfg.StorageDriver,
			Path:       storagePath,
			S3Bucket:   cfg.S3Bucket,
			S3Region:   cfg.S3Region,
			S3Endpoint: cfg.S3Endpoint,
		},
		JWT: config.JWTConfig{
			Secret:     cfg.JwtSecret,
			AccessTtl:  2 * time.Hour,
			RefreshTtl: 168 * time.Hour,
		},
		RateLimit: config.RateLimitConfig{
			LoginThreshold: 5,
			LoginWindow:    5 * time.Minute,
			GlobalRPS:      100,
			DownloadRPS:    50,
		},
		Audit: config.AuditConfig{
			RetentionDays: 180,
		},
		Index: config.IndexConfig{
			RebuildInterval: 5 * time.Minute,
			FormatVersion:   1,
			DegradePolicy:   "db",
		},
		Metrics: config.MetricsConfig{
			AggregateInterval: 5 * time.Minute,
		},
		Admin: config.AdminConfig{
			SuperUsername: cfg.AdminUsername,
			SuperPassword: cfg.AdminPassword,
		},
	}
}

func configToYaml(c *config.Config) ([]byte, error) {
	m := map[string]interface{}{
		"server": map[string]interface{}{
			"port":         c.Server.Port,
			"dataDir":      c.Server.DataDir,
			"readTimeout":  c.Server.ReadTimeout.String(),
			"writeTimeout": c.Server.WriteTimeout.String(),
		},
		"db": map[string]interface{}{
			"driver": c.DB.Driver,
			"dsn":    c.DB.DSN,
		},
		"storage": map[string]interface{}{
			"driver": c.Storage.Driver,
			"path":   c.Storage.Path,
		},
		"jwt": map[string]interface{}{
			"secret":     c.JWT.Secret,
			"accessTtl":  c.JWT.AccessTtl.String(),
			"refreshTtl": c.JWT.RefreshTtl.String(),
		},
		"rateLimit": map[string]interface{}{
			"loginThreshold": c.RateLimit.LoginThreshold,
			"loginWindow":    c.RateLimit.LoginWindow.String(),
			"globalRps":      c.RateLimit.GlobalRPS,
			"downloadRps":    c.RateLimit.DownloadRPS,
		},
		"audit": map[string]interface{}{
			"retentionDays": c.Audit.RetentionDays,
		},
		"index": map[string]interface{}{
			"rebuildInterval": c.Index.RebuildInterval.String(),
			"formatVersion":   c.Index.FormatVersion,
			"degradePolicy":   c.Index.DegradePolicy,
		},
		"metrics": map[string]interface{}{
			"aggregateInterval": c.Metrics.AggregateInterval.String(),
		},
		"admin": map[string]interface{}{
			"superUsername": c.Admin.SuperUsername,
			"superPassword": c.Admin.SuperPassword,
		},
	}

	if c.Storage.S3Bucket != "" {
		storage := m["storage"].(map[string]interface{})
		storage["s3Bucket"] = c.Storage.S3Bucket
		storage["s3Region"] = c.Storage.S3Region
		storage["s3Endpoint"] = c.Storage.S3Endpoint
	}

	return yaml.Marshal(m)
}
