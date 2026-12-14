package helpers

import (
	"xn--gckvb8fzb.com/glides/services/config"
)

const (
	APIDefaultPort             int = 3001
	APIDefaultBodyLimit        int = 4 * 1024 * 1024
	APIDefaultConcurrency      int = 256 * 1024
	APIDefaultRateLimitGuest   int = 120
	APIDefaultRateLimitUser    int = 600
	APIDefaultRateLimitAuth    int = 10
	APIDefaultRateLimitAddress int = 600
	APIDefaultRequestTimeout   int = 30
	WebDefaultRequestTimeout   int = 30
	WebDefaultRateLimitAuth    int = 10
	WebDefaultRateLimitPost    int = 20
	WebDefaultRateLimitSearch  int = 30
	WebDefaultRateLimitSignup  int = 10
	WebDefaultSignupMinSeconds int = 3
	MaxPage                    int = 1_000_000
)

type APIConfig struct {
	Enable             bool     `koanf:"Enable"`
	BindIP             string   `koanf:"BindIP"`
	Port               int      `koanf:"Port"`
	BodyLimit          int      `koanf:"BodyLimit"`
	Concurrency        int      `koanf:"Concurrency"`
	ProxyHeader        string   `koanf:"ProxyHeader"`
	EnableIPValidation bool     `koanf:"EnableIPValidation"`
	TrustProxy         bool     `koanf:"TrustProxy"`
	TrustLoopback      bool     `koanf:"TrustLoopback"`
	TrustProxies       []string `koanf:"TrustProxies"`
	ReduceMemoryUsage  bool     `koanf:"ReduceMemoryUsage"`
	ServerHeader       string   `koanf:"ServerHeader"`
	RateLimitGuest     int      `koanf:"RateLimitGuest"`
	RateLimitUser      int      `koanf:"RateLimitUser"`
	RateLimitAuth      int      `koanf:"RateLimitAuth"`
	RateLimitAddress   int      `koanf:"RateLimitAddress"`
	CORSOrigins        []string `koanf:"CORSOrigins"`
	RequestTimeout     int      `koanf:"RequestTimeout"`
}

type ServerConfig struct {
	Enable             bool     `koanf:"Enable"`
	BindIP             string   `koanf:"BindIP"`
	Port               int      `koanf:"Port"`
	BodyLimit          int      `koanf:"BodyLimit"`
	Concurrency        int      `koanf:"Concurrency"`
	ProxyHeader        string   `koanf:"ProxyHeader"`
	EnableIPValidation bool     `koanf:"EnableIPValidation"`
	TrustProxy         bool     `koanf:"TrustProxy"`
	TrustLoopback      bool     `koanf:"TrustLoopback"`
	TrustProxies       []string `koanf:"TrustProxies"`
	ReduceMemoryUsage  bool     `koanf:"ReduceMemoryUsage"`
	ServerHeader       string   `koanf:"ServerHeader"`
	RequestTimeout     int      `koanf:"RequestTimeout"`
	RateLimitAuth      int      `koanf:"RateLimitAuth"`
	RateLimitPost      int      `koanf:"RateLimitPost"`
	RateLimitSearch    int      `koanf:"RateLimitSearch"`
	RateLimitSignup    int      `koanf:"RateLimitSignup"`
	SignupMinSeconds   int      `koanf:"SignupMinSeconds"`
	LinkKey            string   `koanf:"LinkKey"`
}

func NewAPIConfig() APIConfig {
	return APIConfig{
		Port:             APIDefaultPort,
		BodyLimit:        APIDefaultBodyLimit,
		Concurrency:      APIDefaultConcurrency,
		RateLimitGuest:   APIDefaultRateLimitGuest,
		RateLimitUser:    APIDefaultRateLimitUser,
		RateLimitAuth:    APIDefaultRateLimitAuth,
		RateLimitAddress: APIDefaultRateLimitAddress,
		RequestTimeout:   APIDefaultRequestTimeout,
	}
}

func APIConfigFrom(cfg *config.Config) (api APIConfig, err error) {
	api = NewAPIConfig()

	if err = cfg.Unmarshal("API", &api); err != nil {
		return NewAPIConfig(), err
	}

	return api, nil
}

func NewWebConfig() ServerConfig {
	return ServerConfig{
		RequestTimeout:   WebDefaultRequestTimeout,
		RateLimitAuth:    WebDefaultRateLimitAuth,
		RateLimitPost:    WebDefaultRateLimitPost,
		RateLimitSearch:  WebDefaultRateLimitSearch,
		RateLimitSignup:  WebDefaultRateLimitSignup,
		SignupMinSeconds: WebDefaultSignupMinSeconds,
	}
}

func WebConfigFrom(cfg *config.Config) (web ServerConfig, err error) {
	web = NewWebConfig()

	if err = cfg.Unmarshal("Web", &web); err != nil {
		return NewWebConfig(), err
	}

	return web, nil
}

type UsersConfig struct {
	OTPKey string `koanf:"OTPKey"`
}

func UsersConfigFrom(cfg *config.Config) (users UsersConfig, err error) {
	if err = cfg.Unmarshal("Users", &users); err != nil {
		return UsersConfig{}, err
	}

	return users, nil
}

type AttachmentsConfig struct {
	OnUploadHook string `koanf:"OnUploadHook"`
}

func AttachmentsConfigFrom(cfg *config.Config) (attachments AttachmentsConfig, err error) {
	if err = cfg.Unmarshal("Attachments", &attachments); err != nil {
		return AttachmentsConfig{}, err
	}

	return attachments, nil
}
