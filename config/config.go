package config

type Configuration struct {
	Server   Server   `mapstructure:"server" json:"server"`
	Database Database `mapstructure:"database" json:"database"`
	Redis    Redis    `mapstructure:"redis" json:"redis"`
	Jwt      Jwt      `mapstructure:"jwt" json:"jwt"`
	Log      Log      `mapstructure:"log" json:"log"`
}

type Server struct {
	Port int    `mapstructure:"port" json:"port"`
	Mode string `mapstructure:"mode" json:"mode"`
}

type Database struct {
	Driver   string `mapstructure:"driver" json:"driver"`
	Host     string `mapstructure:"host" json:"host"`
	Port     int    `mapstructure:"port" json:"port"`
	Username string `mapstructure:"username" json:"username"`
	Password string `mapstructure:"password" json:"password"`
	Dbname   string `mapstructure:"dbname" json:"dbname"`
	Charset  string `mapstructure:"charset" json:"charset"`
}

type Redis struct {
	Addr     string `mapstructure:"addr" json:"addr"`
	Password string `mapstructure:"password" json:"password"`
	Db       int    `mapstructure:"db" json:"db"`
}

type Jwt struct {
	Secret string `mapstructure:"secret" json:"secret"`
	Expire int64  `mapstructure:"expire" json:"expire"`
}

type Log struct {
	Path  string `mapstructure:"path" json:"path"`
	Level string `mapstructure:"level" json:"level"`
}
