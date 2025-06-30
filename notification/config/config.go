package config

import (
	"os"
	"strconv"
	"time"

	"go.uber.org/zap"
)

const (
	envAccessTTL       = "ACCESS_TTL"
	envRefreshTTL      = "REFRESH_TTL"
	envVerifyLinkTTL   = "VERIFY_LINK_TTL"
	envShutdownTimeout = "SHUTDOWN_TIMEOUT"

	parseShutdownTimeoutError    = "config: parse server shutdown timeout error"
	parseRpcShutdownTimeoutError = "config: parse rpc server shutdown timeout error"
	parseTokenTTlError           = "config: parse token ttl error"
)

type AppConfNotify struct {
	APIUrl        string        `yaml:"api_url"`
	Environment   string        `yaml:"environment"`
	Domain        string        `yaml:"domain"`
	EmailProvider EmailProvider `yaml:"email_provider"`
	Logger        Logger        `yaml:"logger"`
	MQ            MQ            `yaml:"mq"`
}

type MQ struct {
	NameMQ   string `yaml:"name_mq"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
}

type Logger struct {
	Level string `yaml:"level"`
}

type Email struct {
	VerifyLinkTTL time.Duration `yaml:"verify_link_ttl"`
	From          string        `yaml:"from"`
	Port          string        `yaml:"port"`
	Credentials   Credentials   `json:"-" yaml:"credentials"`
}

type Phone struct {
	VerifyCodeTTL time.Duration `yaml:"verify_code_ttl"`
	Credentials   Credentials   `json:"-" yaml:"credentials"`
}

type EmailProvider struct {
	Email Email `yaml:"email"`
	Phone Phone `yaml:"phone"`
}

type Credentials struct {
	Host        string `json:"-" yaml:"host"`
	Login       string `json:"-" yaml:"login"`
	Password    string `json:"-" yaml:"password"`
	AccessToken string `json:"-" yaml:"access_token"`
	Secret      string `json:"-" yaml:"secret"`
	Key         string `json:"-" yaml:"key"`
	FilePath    string `json:"-" yaml:"file_path"`
}

type Server struct {
	Port            string        `yaml:"port"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

func NewAppConfNotify() AppConfNotify {
	return AppConfNotify{
		MQ: MQ{
			NameMQ:   os.Getenv("RABBIT_USER"),
			Password: os.Getenv("RABBIT_PASSWORD"),
			Host:     os.Getenv("RABBIT_HOST"),
			Port:     os.Getenv("RABBIT_PORT"),
			Name:     os.Getenv("EXCHANGE_NAME"),
			Type:     os.Getenv("EXCHANGE_TYPE"),
		},
	}
}

func (a *AppConfNotify) Init(logger *zap.Logger) {
	verifyLinkTTL, err := strconv.Atoi(os.Getenv(envVerifyLinkTTL))
	if err != nil {
		logger.Fatal(parseTokenTTlError)
	}

	a.EmailProvider.Email.From = os.Getenv("EMAIL_FROM")
	a.EmailProvider.Email.Port = os.Getenv("EMAIL_PORT")
	a.EmailProvider.Email.Credentials.Host = os.Getenv("EMAIL_HOST")
	a.EmailProvider.Email.Credentials.Login = os.Getenv("EMAIL_LOGIN")
	a.EmailProvider.Email.Credentials.Password = os.Getenv("EMAIL_PASSWORD")

	a.Domain = os.Getenv("DOMAIN")
	a.APIUrl = os.Getenv("API_URL")
	a.Environment = os.Getenv("ENV")

	a.EmailProvider.Email.VerifyLinkTTL = time.Duration(verifyLinkTTL) * time.Minute
}
