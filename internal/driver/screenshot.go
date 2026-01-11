package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/tebeka/selenium"
)

func SaveScreenshot(wd selenium.WebDriver, dir, name string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	png, err := wd.Screenshot()
	if err != nil {
		return "", err
	}

	filename := fmt.Sprintf("%s_%s.png", time.Now().Format("20060102_150405"), name)
	full := filepath.Join(dir, filename)

	if err := os.WriteFile(full, png, 0o644); err != nil {
		return "", err
	}
	return full, nil
}
