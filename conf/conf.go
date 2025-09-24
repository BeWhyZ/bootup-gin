package conf

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"

	"example.com/platform/bootup/pkg/constantx"
	"example.com/platform/pkg/inject"

	"example.com/common/dva-go/dva"
	contentpb "example.com/common/protos/platform/content/content_go_proto"

	"github.com/sirupsen/logrus"
)

var (
	dvaClient        dva.Client
	ConfigIns        = new(Config)
	PromptsConfIns   = new(PromptsWatcherConfig)
	InternalUsersIns = new(InternalUsersConfig)
)

// Config application configuration
type Config struct {
	Mode AppMode `json:"mode" env:"APP_ENV"`

	GRPCAddr string `json:"grpc_addr"`

	SentryDSN string `json:"sentry_dsn"`
	Tracing   struct {
		SampleRate float64 `json:"sample_rate"`
	} `json:"tracing"`

	Metrics struct {
		Addr string `json:"addr"`
	} `json:"metrics"`

	Mysql struct {
		DSN    string `json:"dsn"`
		NeoDSN string `json:"neo_dsn"`
	} `json:"mysql"`

	Cron struct {
		UserDailyTaskExecuteTime string `json:"user_daily_task_execute_cron"`
	}

	HTTP struct {
		Timeout                    int      `json:"timeout"`
		ShutdownTimeoutMillisecond int      `json:"shutdown_timeout_millisecond"`
		Addr                       string   `json:"addr"`
		AllowOriginsDomains        []string `json:"allow_origins_domains"`
		AllowMethods               []string `json:"allow_methods"`
		AllowHeaders               []string `json:"allow_headers"`
		Domain                     string   `json:"domain"`
		ExposeHeaders              []string `json:"expose_headers"`
	} `json:"http"`

	Kafka struct {
		PayToLMS struct {
			Addrs         []string `json:"addrs"`
			Version       string   `json:"version"`
			Topic         string   `json:"topic"`
			ConsumerGroup string   `json:"consumer_group"`
			SASL          bool     `json:"sasl"`
			Username      string   `json:"username"`
			Password      string   `json:"password"`
		} `json:"pay_to_content"`
	} `json:"kafka"`

	Redis Redis `json:"redis"`

	JwtConfig struct {
		Secret  string `json:"secret"`
		Expired int64  `json:"expired"`
	} `json:"jwt_config"`
	OSS OSS `json:"oss"`

	Cms CmsAsset `json:"cms_asset"`

	Services struct {
		Pay          GrpcClientConfig `json:"pay"`
		CMS          GrpcClientConfig `json:"cms"`
		Subscription GrpcClientConfig `json:"subscription"`
		AuthService  GrpcClientConfig `json:"auth_service"`
		UserService  GrpcClientConfig `json:"user_service"`
	} `json:"services"`

	PayUPC struct {
		Product struct {
			ProductIELTS string `json:"product_ielts"`
		} `json:"product"`
		VariationTopicMap map[string]struct {
			Focus   contentpb.FocusType   `json:"focus"`
			Section contentpb.SectionType `json:"section"`
		} `json:"Variation_topic_map"`
	} `json:"pay_upc"`

	CronTasksSchedule struct {
		UserDailyTask string `json:"user_daily_task"`
	} `json:"cron_tasks_schedule"`

	OneApi OneApi `json:"one_api"`
}

type (
	OneApi struct {
		BaseHost  string `json:"base_host"`
		AccessKey string `json:"access_key"`
	}

	GrpcClientConfig struct {
		Host               string `json:"host"`
		DialTimeoutInMsec  uint   `json:"dialTimeoutInMsec"`
		RetryTimeoutInMsec uint   `json:"retryTimeoutInMsec"`
		Attempt            uint   `json:"attempt"`
	}

	CmsAsset struct {
		Target  string `json:"target"`
		UrlHost string `json:"url_host"`
	}

	OSS struct {
		Endpoint        string `json:"endpoint"`
		AccessKeyId     string `json:"access_key_id"`
		AccessKeySecret string `json:"access_key_secret"`
		BucketName      string `json:"bucket_name"`
		Region          string `json:"region"`
		ContentBaseDir  string `json:"content_base_dir"`
		Tag             string `json:"tag"`
	}

	Redis struct {
		Addr               string `json:"addr"`
		DataBase           int    `json:"database"`
		Dial               int64  `json:"dial_timeout"`
		Read               int64  `json:"read_timeout"`
		Write              int64  `json:"write_timeout"`
		Expire             int64  `json:"expire"`
		MaxActive          int    `json:"max_active"`
		TimeoutMS          int    `json:"timeout_ms"`
		Retry              int    `json:"retry"`
		MaxConnLifetimeSec int    `json:"max_conn_lifetime_sec"`
	}
)

func (c *Config) RedisDBNum() int {
	opts, _ := redis.ParseURL(c.Redis.Addr)

	return opts.DB
}

func (c *Config) RedisAddr() string {
	opts, _ := redis.ParseURL(c.Redis.Addr)
	return opts.Addr
}

func (c *Config) Debug() bool {
	return !c.Mode.IsProd()
}

func (c *Config) MetricsEnable() bool {
	return c.Metrics.Addr != ""
}

func (c *Config) setupWorkspaceRootDir() (string, error) {
	// 获取当前工作目录
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	// 查找以项目名结尾的路径
	for {
		if strings.HasSuffix(wd, constantx.AppName) {
			break
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			return "", errors.New("could not find project root directory")
		}
		wd = parent
	}

	return wd, nil
}

var workspaceDirOnce sync.Once
var workspaceDir string

func (c *Config) WorkspaceRootDir() string {
	workspaceDirOnce.Do(func() {
		if workspaceDir == "" {
			if dir, err := c.setupWorkspaceRootDir(); err != nil {
				logrus.WithError(err).Error("failed to setup workspace dir")
			} else {
				workspaceDir = dir
			}
		}
	})
	return workspaceDir
}

var ConfigProvider = wire.NewSet(MustInitConfig)
var MockConfigProvider = wire.NewSet(TestConfigProvider)

func MustInitConfig() *Config {

	c, err := InitConfig()
	if err != nil {
		logrus.WithError(err).Fatal("init config failed")
	}
	return c
}

// InitConfig 初始化config中的一些参数的初始值
func InitConfig() (c *Config, err error) {
	appEnv := os.Getenv("APP_ENV")
	if appEnv == string(AppModeLocal) {
		err = initLocal()
		if err != nil {
			return nil, err
		}
	} else {
		logger := logrus.WithField("method", "InitConfig")
		var err error
		dvaClient, err = NewDvaClient()
		if err != nil {
			logger.WithError(err).Error("failed to create dva client")
			return nil, err
		}

		for _, dKey := range dvaConfigList {
			item, ok := dvaConfigs[dKey]
			if !ok {
				err := fmt.Errorf("dva config %s not found", dKey)
				logger.WithError(err).Error("failed to load config")
				return nil, err
			}
			if err := loadConfig(dKey, item.Destination, item.Encoding); err != nil {
				logger.WithError(err).Errorf("failed to load %s config", string(dKey))
				return nil, err
			}
		}
		dvaClient.Watch(func(event dva.ConfigChangedEvent) {
			lg := logrus.WithField("method", "DvaWatch")
			switch event.Name {
			case string(DvaKeyLlmPrompts):
				var prompts Prompts
				err := DecodingFunc[dvaConfigs[DvaKeyLlmPrompts].Encoding]([]byte(event.Content), &prompts)
				if err != nil {
					lg.WithError(err).Error("failed to decode prompts config")
				}
				PromptsConfIns.Set(&prompts)
				lg.Infof("%v changed to %v", event.Name, prompts)
			case string(DvaKeyInternalUser):
				if ConfigIns.Mode.IsProd() {
					InternalUsersIns.Set(&InternalUsers{})
					return
				}
				var internalUsers InternalUsers
				err := DecodingFunc[dvaConfigs[DvaKeyInternalUser].Encoding]([]byte(event.Content), &internalUsers)
				if err != nil {
					lg.WithError(err).Error("failed to decode internal users config")
				}
				InternalUsersIns.Set(&internalUsers)
				lg.Infof("%v changed to %v", event.Name, internalUsers)
			}
		}, string(DvaKeyLlmPrompts), string(DvaKeyInternalUser))
	}

	inject.Register(func(injector inject.Injector) error {
		injector.Register("conf.Config", ConfigIns)
		return nil
	})

	if ConfigIns.Mode.IsProd() {
		InternalUsersIns.Set(&InternalUsers{})
	}

	return ConfigIns, nil
}

// initLocal 从本地文件加载配置
func initLocal() error {
	logger := logrus.WithField("method", "initLocal")
	conf := &Config{}

	// 拼接配置文件路径
	configPath := filepath.Join(conf.WorkspaceRootDir(), "conf", "app.config.json")

	// 打开配置文件
	file, err := os.Open(configPath)
	if err != nil {
		logger.WithError(err).Errorf("failed to open config file: %s", configPath)
		return err
	}
	defer file.Close()

	// 解析配置文件
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(ConfigIns); err != nil {
		logger.WithError(err).Error("failed to decode config file")
		return err
	}

	internalUserConfigPath := filepath.Join(conf.WorkspaceRootDir(), "conf", "internal_users.config.json")
	fileInternalUser, err := os.Open(internalUserConfigPath)
	if err != nil {
		logger.WithError(err).Errorf("failed to open config file: %s", configPath)
		return err
	}
	defer fileInternalUser.Close()
	var internalUsers InternalUsers
	decoder = json.NewDecoder(fileInternalUser)
	if err := decoder.Decode(&internalUsers); err != nil {
		logger.WithError(err).Error("failed to decode internal users config")
	}
	InternalUsersIns.Set(&internalUsers)

	// 初始化 prompts 配置
	promptsConfigPath := filepath.Join(conf.WorkspaceRootDir(), "conf", "llm_prompts.json")
	filePrompts, err := os.Open(promptsConfigPath)
	if err != nil {
		logger.WithError(err).Errorf("failed to open prompts config file: %s", promptsConfigPath)
		return err
	}
	defer filePrompts.Close()
	var prompts Prompts
	decoder = json.NewDecoder(filePrompts)
	if err := decoder.Decode(&prompts); err != nil {
		logger.WithError(err).Error("failed to decode prompts config")
	}
	PromptsConfIns.Set(&prompts)

	logger.Infof("successfully loaded config from %s", configPath)
	return nil
}

func TestConfigProvider() *Config {
	os.Setenv("APP_ENV", string(AppModeLocal))
	c, err := InitConfig()
	if err != nil {
		logrus.WithError(err).Fatal("init config failed")
	}
	return c
}
