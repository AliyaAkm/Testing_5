package tests

import (
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"testing_5/internal/pages"
	"testing_5/internal/report"
)

func TestUISuite(t *testing.T) {
	suite.Run(t, new(UISuite))
}

func (s *UISuite) Test_Login_Success() {
	login := pages.NewLoginPage(s.wd)
	inv := pages.NewInventoryPage(s.wd)

	s.rep.AddStep(s.currentTest, report.Info, "Open login page", "")
	s.Require().NoError(login.Open(s.cfg.BaseURL))

	s.rep.AddStep(s.currentTest, report.Info, "Login with standard_user", "")
	s.Require().NoError(login.Login("standard_user", "secret_sauce"))

	url, _ := s.wd.CurrentURL()
	s.log.Info("current url", zap.String("url", url))
	s.rep.AddStep(s.currentTest, report.Info, "Current URL: "+url, "")

	ok, err := inv.WaitUntilOpened(10 * time.Second)
	s.Require().NoError(err)
	s.Require().True(ok, "inventory page should be opened after login")

	// s.Require().True(false, "force fail to check screenshot")

}
