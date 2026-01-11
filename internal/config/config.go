package config

import "os"

type Config struct {
	BaseURL      string
	ChromeDriver string
	Headless     bool
	ReportDir    string
}

func Load() Config {
	return Config{
		BaseURL:      getEnv("BASE_URL", "https://www.saucedemo.com/"),
		ChromeDriver: getEnv("CHROMEDRIVER_PATH", "chromedriver"),
		Headless:     getEnv("HEADLESS", "false") == "true",
		ReportDir:    getEnv("REPORT_DIR", "reports"),
	}
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
