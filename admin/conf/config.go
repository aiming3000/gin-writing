package conf

import (
	"fmt"
	model "gin-writing/model"
	"log"
	"strings"

	"github.com/spf13/viper"
)

var Config *Configuration

type Configuration struct {
	Service  ServiceConfig  `mapstructure:"service"`
	Mysql    MysqlConfig    `mapstructure:"mysql"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Email    EmailConfig    `mapstructure:"email"`
	Path     PathConfig     `mapstructure:"path"`
	Es       EsConfig       `mapstructure:"es"`
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
	Log      LogConfig      `mapstructure:"log"`
}

type ServiceConfig struct {
	AppMode     string `mapstructure:"AppMode"`
	HttpPort    int    `mapstructure:"HttpPort"`
	UploadModel string `mapstructure:"UploadModel"`
}

type MysqlConfig struct {
	Prefix       string `mapstructure:"prefix"`
	Port         string `mapstructure:"port"`
	Config       string `mapstructure:"config"`
	DbName       string `mapstructure:"db-name"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Path         string `mapstructure:"path"`
	Engine       string `mapstructure:"engine"`
	LogMode      string `mapstructure:"log-mode"`
	MaxIdleConns int    `mapstructure:"max-idle-conns"`
	MaxOpenConns int    `mapstructure:"max-open-conns"`
	Singular     bool   `mapstructure:"singular"`
	LogZap       bool   `mapstructure:"log-zap"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type EmailConfig struct {
	ValidEmail string `mapstructure:"ValidEmail"`
	SmtpHost   string `mapstructure:"SmtpHost"`
	SmtpEmail  string `mapstructure:"SmtpEmail"`
	SmtpPass   string `mapstructure:"SmtpPass"`
}

type PathConfig struct {
	Host        string `mapstructure:"Host"`
	ProductPath string `mapstructure:"ProductPath"`
	AvatarPath  string `mapstructure:"AvatarPath"`
}

type EsConfig struct {
	EsHost  string `mapstructure:"EsHost"`
	EsPort  int    `mapstructure:"EsPort"`
	EsIndex string `mapstructure:"EsIndex"`
}

type RabbitMQConfig struct {
	RabbitMQ         string `mapstructure:"RabbitMQ"`
	RabbitMQUser     string `mapstructure:"RabbitMQUser"`
	RabbitMQPassWord string `mapstructure:"RabbitMQPassWord"`
	RabbitMQHost     string `mapstructure:"RabbitMQHost"`
	RabbitMQPort     int    `mapstructure:"RabbitMQPort"`
}

type LogConfig struct {
	Path  string `mapstructure:"path"`
	Level string `mapstructure:"level"`
}

func InitConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./admin/conf")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	Config = &Configuration{}
	if err := viper.Unmarshal(Config); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}

	fmt.Println("Config initialized successfully")
	mysql := Config.Mysql
	//初始化MySQL
	pathRead := strings.Join([]string{mysql.Username, ":", mysql.Password, "@tcp(", mysql.Path, ":", mysql.Port, ")/", mysql.DbName, "?", mysql.Config}, "")
	pathWrite := strings.Join([]string{mysql.Username, ":", mysql.Password, "@tcp(", mysql.Path, ":", mysql.Port, ")/", mysql.DbName, "?", mysql.Config}, "")
	model.Database(pathRead, pathWrite)
}