package logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Level       string `envconfig:"LEVEL" default:"info"`
	Environment string `envconfig:"ENV" default:"development"`

	FileEnabled bool   `envconfig:"FILE_ENABLED" default:"false"` //Включение записи в файл
	Folder      string `envconfig:"FOLDER" default:"./logs"`

	MaxSize    int  `envconfig:"MAX_SIZE" default:"100"`  //максимальный размер файла в МБ
	MaxBackups int  `envconfig:"MAX_BACKUPS" default:"5"` //кол-во старых файлов
	MaxAge     int  `envconfig:"MAX_AGE" default:"14"`    //срок хранения
	Compress   bool `envconfig:"COMPRESS" default:"true"` //сжатие старых файлов в gzip
}

func NewConfig() (Config, error) {
	var cfg Config

	if err := envconfig.Process("LOGGER", &cfg); err != nil {
		return Config{}, fmt.Errorf("failed process config:%w", err)
	}

	return cfg, nil
}

func NewConfigMust() Config {
	cfg, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("failed to get config:%w", err)
		panic(err)
	}

	return cfg
}
