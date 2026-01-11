package pages

import (
	"github.com/tebeka/selenium"
	"time"
)

type InventoryPage struct {
	wd selenium.WebDriver
}

func NewInventoryPage(wd selenium.WebDriver) InventoryPage {
	return InventoryPage{wd: wd}
}

func (p InventoryPage) IsOpened() (bool, error) {
	_, err := p.wd.FindElement(selenium.ByClassName, "inventory_list")
	if err != nil {
		return false, nil
	}
	return true, nil
}
func (p InventoryPage) WaitUntilOpened(timeout time.Duration) (bool, error) {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		_, err := p.wd.FindElement(selenium.ByID, "inventory_container")
		if err == nil {
			return true, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false, nil
}
