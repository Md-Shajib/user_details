package config

type Config struct {
	App			AppConfig 		`mapstructure:"app"`
	ServerPort	ServerConfig 	`mapstructure:"server"`
	PostgresDB	DBConfig		`mapstructure:"postgres"`
}

type AppConfig struct {
	Name 		string 		`mapstructure:"name"`
	Version 	string		`mapstructure:"version"`
}

type ServerConfig struct {
	ServerPort 	 string		`mapstructure:"address"`
}

type DBConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	DBname   string `mapstructure:"name"`
	UserName string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	SSLMode  string `mapstructure:"sslmode"`
}
