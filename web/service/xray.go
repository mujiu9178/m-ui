package service

import (
	"encoding/json"
	"errors"
	"go.uber.org/atomic"
	"sync"
	"x-ui/logger"
	"x-ui/singbox"
)

var p *singbox.Process
var lock sync.Mutex
var isNeedSingBoxRestart atomic.Bool
var result string

type SingBoxService struct {
	inboundService InboundService
	settingService SettingService
}

func (s *SingBoxService) IsSingBoxRunning() bool {
	return p != nil && p.IsRunning()
}

func (s *SingBoxService) GetSingBoxErr() error {
	if p == nil {
		return nil
	}
	return p.GetErr()
}

func (s *SingBoxService) GetSingBoxResult() string {
	if result != "" {
		return result
	}
	if s.IsSingBoxRunning() {
		return ""
	}
	if p == nil {
		return ""
	}
	result = p.GetResult()
	return result
}

func (s *SingBoxService) GetSingBoxVersion() string {
	if p == nil {
		return "Unknown"
	}
	return p.GetVersion()
}

func (s *SingBoxService) GetSingBoxConfig() (*singbox.Config, error) {
	templateConfig, err := s.settingService.GetSingBoxConfigTemplate()
	if err != nil {
		return nil, err
	}

	singBoxConfig := &singbox.Config{}
	err = json.Unmarshal([]byte(templateConfig), singBoxConfig)
	if err != nil {
		return nil, err
	}

	inbounds, err := s.inboundService.GetAllInbounds()
	if err != nil {
		return nil, err
	}
	for _, inbound := range inbounds {
		if !inbound.Enable {
			continue
		}
		inboundConfig, err := inbound.GenSingBoxInboundConfig()
		if err != nil {
			return nil, err
		}
		singBoxConfig.AddInbound(inboundConfig)
	}
	return singBoxConfig, nil
}

func (s *SingBoxService) RestartSingBox(isForce bool) error {
	lock.Lock()
	defer lock.Unlock()
	logger.Debug("restart sing-box, force:", isForce)

	singBoxConfig, err := s.GetSingBoxConfig()
	if err != nil {
		return err
	}

	if p != nil && p.IsRunning() {
		if !isForce && p.GetConfig().Equals(singBoxConfig) {
			logger.Debug("not need to restart sing-box")
			return nil
		}
		if err := singbox.Check(singBoxConfig); err != nil {
			return err
		}
		p.Stop()
	}

	p = singbox.NewProcess(singBoxConfig)
	result = ""
	return p.Start()
}

func (s *SingBoxService) StopSingBox() error {
	lock.Lock()
	defer lock.Unlock()
	logger.Debug("stop sing-box")
	if s.IsSingBoxRunning() {
		return p.Stop()
	}
	return errors.New("sing-box is not running")
}

func (s *SingBoxService) SetToNeedRestart() {
	isNeedSingBoxRestart.Store(true)
}

func (s *SingBoxService) IsNeedRestartAndSetFalse() bool {
	return isNeedSingBoxRestart.CAS(true, false)
}
