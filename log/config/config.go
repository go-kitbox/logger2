package config

type Config struct {
    Log struct {
        Level string `yaml:"level"`
    } `yaml:"log"`
    Gorm struct {
        LogLevel string `yaml:"logLevel"`
    } `yaml:"gorm"`
}
