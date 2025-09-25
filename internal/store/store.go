package store

import (
	"fmt"

	"github.com/Lxrdjss/GoTP4/internal/contact"
	"github.com/spf13/viper"
)

type Storer interface {
	Add(c contact.Contact) (contact.Contact, error)
	List() ([]contact.Contact, error)
	Update(c contact.Contact) (contact.Contact, error)
	Delete(id uint) error
	GetByID(id uint) (contact.Contact, error)
	Close() error
}

type Config struct {
	Type     string `mapstructure:"type"`
	DBPath   string `mapstructure:"db_path"`
	JSONPath string `mapstructure:"json_path"`
}

func LoadConfig() (Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")
	viper.SetDefault("type", "memory")
	viper.SetDefault("db_path", "./mini_crm.db")
	viper.SetDefault("json_path", "./contacts.json")

	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func NewStore(cfg Config) (Storer, error) {
	switch cfg.Type {
	case "gorm":
		return NewGORMStore(cfg.DBPath)
	case "json":
		return NewJSONStore(cfg.JSONPath)
	case "memory":
		return NewMemoryStore(), nil
	default:
		return nil, fmt.Errorf("backend inconnu: %s", cfg.Type)
	}
}