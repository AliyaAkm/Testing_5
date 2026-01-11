package tests

import (
	"os"
	"path/filepath"

	"github.com/stretchr/testify/suite"
	"github.com/tebeka/selenium"
	"go.uber.org/zap"

	"testing_5/internal/config"
	"testing_5/internal/driver"
	"testing_5/internal/logger"
	"testing_5/internal/report"
)

type UISuite struct {
	suite.Suite

	cfg    config.Config
	log    *zap.Logger
	wd     selenium.WebDriver
	stopWD func() error

	rep         *report.Report
	currentTest int
}

func (s *UISuite) SetupSuite() {
	s.cfg = config.Load()

	_ = os.MkdirAll(s.cfg.ReportDir, 0o755)

	l, err := logger.New()
	s.Require().NoError(err)
	s.log = l
	s.log.Info("suite started", zap.Any("cfg", s.cfg))

	s.rep = report.New(s.cfg.ReportDir)
}

func (s *UISuite) TearDownSuite() {
	if s.wd != nil && s.stopWD != nil {
		_ = s.stopWD()
	}

	out, err := s.rep.Flush()
	s.Require().NoError(err)
	s.log.Info("report generated", zap.String("file", out))

	_ = s.log.Sync()
}

func (s *UISuite) SetupTest() {
	s.currentTest = s.rep.AddTest(s.T().Name())
	s.rep.AddStep(s.currentTest, report.Info, "Test started", "")

	f := driver.WebDriverFactory{
		ChromeDriverPath: s.cfg.ChromeDriver,
		Headless:         s.cfg.Headless,
	}

	wd, stop, err := f.Start()
	s.Require().NoError(err)

	s.wd = wd
	s.stopWD = stop

	s.rep.AddStep(s.currentTest, report.Info, "WebDriver started", "")
	s.log.Info("test started", zap.String("name", s.T().Name()))
}

func (s *UISuite) TearDownTest() {
	if s.rep == nil || s.currentTest < 0 || s.currentTest >= len(s.rep.Tests) {
		if s.wd != nil && s.stopWD != nil {
			_ = s.stopWD()
		}
		return
	}
	if s.T().Failed() && s.wd != nil {
		p, err := driver.SaveScreenshot(
			s.wd,
			filepath.Join(s.cfg.ReportDir, "screenshots"),
			safeName(s.T().Name()),
		)
		if err == nil {
			rel := filepath.ToSlash(
				filepath.Join("screenshots", filepath.Base(p)),
			)
			s.rep.AddStep(
				s.currentTest,
				report.Fail,
				"Test failed (screenshot captured)",
				rel,
			)
		} else {
			s.rep.AddStep(s.currentTest, report.Fail, "Test failed (screenshot error)", "")
			s.log.Error("screenshot error", zap.Error(err))
		}
	} else {
		s.rep.AddStep(s.currentTest, report.Pass, "Test passed", "")
	}

	if s.wd != nil && s.stopWD != nil {
		_ = s.stopWD()
	}

	s.log.Info("test finished", zap.String("name", s.T().Name()))
}

func safeName(v string) string {
	out := make([]rune, 0, len(v))
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			out = append(out, r)
		} else {
			out = append(out, '_')
		}
	}
	return string(out)
}
