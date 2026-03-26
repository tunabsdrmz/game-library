package config

// App is filled in main after loading env; other packages read settings from here.
var App Config

type Config struct {
	Port string
	Db DBConfig
	JwtSecret string
}

type DBConfig struct {
	Addr string
	Username string
	DbName string
}