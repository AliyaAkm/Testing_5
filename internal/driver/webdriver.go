package driver

import (
	"fmt"
	"time"

	"github.com/tebeka/selenium"
)

type WebDriverFactory struct {
	ChromeDriverPath string
	Headless         bool
}

func (f WebDriverFactory) Start() (selenium.WebDriver, func() error, error) {
	const port = 9515

	service, err := selenium.NewChromeDriverService(f.ChromeDriverPath, port)
	if err != nil {
		return nil, nil, fmt.Errorf("start chromedriver service: %w", err)
	}

	caps := selenium.Capabilities{"browserName": "chrome"}
	chromeArgs := []string{
		"--window-size=1440,900",
	}
	if f.Headless {
		chromeArgs = append(chromeArgs, "--headless=new")
	}
	caps["goog:chromeOptions"] = map[string]any{
		"args": chromeArgs,
	}

	wd, err := selenium.NewRemote(caps, fmt.Sprintf("http://localhost:%d/wd/hub", port))
	if err != nil {
		_ = service.Stop()
		return nil, nil, fmt.Errorf("create webdriver: %w", err)
	}

	_ = wd.SetImplicitWaitTimeout(2 * time.Second)

	cleanup := func() error {
		_ = wd.Quit()
		return service.Stop()
	}

	return wd, cleanup, nil
}
