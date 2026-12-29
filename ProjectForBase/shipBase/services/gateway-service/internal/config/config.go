package config

type Config struct {
	ServerPort       string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	AdminStateNumber string
}

func Load() *Config {
	return &Config{
		ServerPort:       "8080",
		DBHost:           "localhost",
		DBPort:           "5433",
		DBUser:           "boatbase",
		DBPassword:       "boatbase123",
		DBName:           "boatbase",
		AdminStateNumber: "A123MM",
	}

}
