package config_loader

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port string `mapstructure:"port"`
	} `mapstructure:"server"`

	Python struct {
		API string `mapstructure:"api"`
	} `mapstructure:"python"`

	Database struct {
		Name string `mapstructure:"name"`
	} `mapstructure:"database"`

	Upload struct {
		Dir string `mapstructure:"dir"`
	} `mapstructure:"upload"`

	Worker struct {
		// 注意：这里的标签必须和 dev.yaml 里的 key 完全一致（通常是下划线）
		PoolSize  int `mapstructure:"pool_size"`
		QueueSize int `mapstructure:"queue_size"`
	} `mapstructure:"worker"`
}

var AppConfig Config

func InitConfig(env string) {
	viper.SetConfigName(env)
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")

	err := viper.ReadInConfig()
	if err != nil {
		panic("配置加载失败")
	}

	viper.Unmarshal(&AppConfig)
}
