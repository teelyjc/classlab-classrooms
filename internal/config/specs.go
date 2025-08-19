package config

type ConfigSpecs struct {
	Server     ServerConfig     `json:"server" yaml:"server"`
	Session    SessionConfig    `json:"session" yaml:"session"`
	Postgresql PostgreSQLConfig `json:"postgresql" yaml:"postgresql"`
	Storage    MinIOConfig      `json:"storage" yaml:"storage"`
}

type ServerConfig struct {
	Host string   `json:"host" yaml:"host"`
	Port string   `json:"port" yaml:"port"`
	Cors []string `json:"cors" yaml:"cors"`
}

type SessionConfig struct {
	Secret             string `json:"secret" yaml:"secret"`
	SessionExpiresTime string `json:"sessionExpiresTime" yaml:"sessionExpiresTime"`
}

type PostgreSQLConfig struct {
	Host     string `json:"host" yaml:"host"`
	Port     string `json:"port" yaml:"port"`
	User     string `json:"user" yaml:"user"`
	Password string `json:"password" yaml:"password"`
	Database string `json:"database" yaml:"database"`
}

type MinIOConfig struct {
	Endpoint  string `json:"endpoint" yaml:"endpoint"`
	AccessKey string `json:"accessKey" yaml:"accessKey"`
	SecretKey string `json:"secretKey" yaml:"secretKey"`
	Bucket    string `json:"bucket" yaml:"bucket"`
}
