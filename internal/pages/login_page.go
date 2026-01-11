package pages

import "github.com/tebeka/selenium"

type LoginPage struct {
	wd selenium.WebDriver
}

func NewLoginPage(wd selenium.WebDriver) LoginPage {
	return LoginPage{wd: wd}
}

func (p LoginPage) Open(url string) error {
	return p.wd.Get(url)
}

func (p LoginPage) Login(username, password string) error {
	user, err := p.wd.FindElement(selenium.ByID, "user-name")
	if err != nil {
		return err
	}
	pass, err := p.wd.FindElement(selenium.ByID, "password")
	if err != nil {
		return err
	}
	btn, err := p.wd.FindElement(selenium.ByID, "login-button")
	if err != nil {
		return err
	}

	_ = user.Clear()
	if err := user.SendKeys(username); err != nil {
		return err
	}
	_ = pass.Clear()
	if err := pass.SendKeys(password); err != nil {
		return err
	}
	return btn.Click()
}
