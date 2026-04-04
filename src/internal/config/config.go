package config

var Conf = new(Config)

type Config struct {
	App           ApplicationConfig   `mapstructure:"app"`
	Log           LoggerConfig        `mapstructure:"log"`
	DB            DBConfig            `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Email         EmailConfig         `mapstructure:"email"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	Oss           OssConfig           `mapstructure:"oss"`
	Elasticsearch ElasticsearchConfig `mapstructure:"elasticsearch"`
	MQ            MQConfig            `mapstructure:"mq"`
	Coze          CozeConfig          `mapstructure:"coze"`
}

type ApplicationConfig struct {
	Host        string `mapstructure:"host"`
	Port        int    `mapstructure:"port"`
	Env         string `mapstructure:"env"`
	LogfilePath string `mapstructure:"log_file_path"`
	ImagePath   string `mapstructure:"image_path"`
}
type LoggerConfig struct {
	Level    int8   `mapstructure:"level"`     // 0=Panic 1=Fatal 2=Error 3=Warn 4=Info 5=Debug 6=Trace
	Format   string `mapstructure:"format"`    // "json" | "text"（预留，实际由 isTTY 决定）
	Director string `mapstructure:"director"`  // 日志目录，如 "./logs"，空则不写文件
	ShowLine bool   `mapstructure:"show_line"` // 是否打印调用行
}

type DBConfig struct {
	Driver []string `mapstructure:"driver"`
	MySQL  struct {
		AutoMigrate bool   `mapstructure:"migrate"`
		Dsn         string `mapstructure:"dsn"`
	} `mapstructure:"mysql"`
	Milvus struct {
		Address string `mapstructure:"address"`
		Name    string `mapstructure:"name"`
	} `mapstructure:"milvus"`
	PostgreSQL struct {
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		Database string `mapstructure:"database"`
		Username string `mapstructure:"username"`
		Password string `mapstructure:"password"`
	} `mapstructure:"postgresql"`
}

type MQConfig struct {
	Enabled  []string `mapstructure:"enabled"`
	RabbitMQ struct {
		Dsn             string `mapstructure:"dsn"`
		ChannelPoolSize string `mapstructure:"channel_pool_size"`
	} `mapstructure:"rabbitmq"`
	Kafka struct {
		Brokers []string `mapstructure:"brokers"`
		host    string   `mapstructure:"host"`
		port    int      `mapstructure:"port"`
	} `mapstructure:"kafka"`
}

type RedisConfig struct {
	Enable   bool   `mapstructure:"enable"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type EmailConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	UserName string `mapstructure:"user_name"`
	Password string `mapstructure:"password"`
}

type JWTConfig struct {
	Secret string `mapstructure:"secret"`
}

type OssConfig struct {
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	BucketName      string `mapstructure:"bucket_name"`
}

type ElasticsearchConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	UserName string `mapstructure:"user_name"`
	Password string `mapstructure:"password"`
}
type CozeConfig struct {
	Token string `mapstructure:"token"`
	//BotID string `mapstructure:"botID"`
}
