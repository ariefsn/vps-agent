package apps

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"time"

	"github.com/ariefsn/vps/helper"
	"github.com/ariefsn/vps/logger"
	"github.com/ariefsn/vps/models"
)

type fastfetchApp struct {
}

// GetFastfetchDataStream implements models.FastfetchApp.
func (s *fastfetchApp) GetFastfetchDataStream(ctx context.Context, input models.FastfetchStreamInput) (<-chan *models.FastfetchStreamResult, error) {
	ch := make(chan *models.FastfetchStreamResult)
	interval := 60000
	if input.Interval > 0 {
		interval = input.Interval
	}

	go func() {
		defer close(ch)

		for {
			result := &models.FastfetchStreamResult{}
			data, err := s.GetFastfetchData(ctx)
			if err != nil {
				logger.Error(err, models.M{"message": "error getting fastfetch data", "input": input})
				result.Message = err.Error()
				ch <- result
				return
			}

			result.Data = data

			select {
			case <-ctx.Done():
				logger.Info("Subscription Closed", models.M{"message": "context done, closing subscription", "input": input})
				return
			case ch <- result:
				time.Sleep(time.Millisecond * time.Duration(interval))
			}
		}
	}()

	return ch, nil
}

func (s *fastfetchApp) GetFastfetchData(ctx context.Context) (*models.FastfetchResult, error) {
	cmd := exec.Command("fastfetch", "--format", "json")

	if os.Getenv("TERM") == "go" || os.Getenv("TERM") == "" {
		os.Setenv("TERM", "xterm-256color")
	}

	osEnv := os.Environ()
	cmd.Env = append(cmd.Env, osEnv...)

	output, err := cmd.Output()
	if err != nil {
		logger.Error(err, models.M{
			"service": "GetFastfetchData",
			"event":   "excute command",
		})
		return nil, err
	}

	// Parsing JSON output fastfetch
	var items []models.FastfetchItem
	if err := json.Unmarshal(output, &items); err != nil {
		return nil, err
	}

	result := models.FastfetchResult{}

	logErrorParse := func(event string, err error) {
		logger.Error(err, models.M{
			"service": "GetFastfetchData",
			"event":   event,
		})
	}

	for _, item := range items {
		itemErr := helper.FromPtr(item.Error, "")
		if itemErr != "" {
			logger.Info("fastfetch item error", models.M{
				"type":  item.Type,
				"error": itemErr,
			})
			continue
		}

		switch item.Type {
		case models.FastfetchTypeTitle:
			var target models.FastfetchTitle
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseTitle", err)
				continue
			}
			result.Title = target
		case models.FastfetchTypeOS:
			var target models.FastfetchOS
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseOS", err)
				continue
			}
			result.OS = target
		case models.FastfetchTypeKernel:
			var target models.FastfetchKernel
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseKernel", err)
				continue
			}
			result.Kernel = target
		case models.FastfetchTypeHost:
			var target models.FastfetchHost
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseHost", err)
				continue
			}
			result.Host = target
		case models.FastfetchTypeUptime:
			var target models.FastfetchUptime
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseUptime", err)
				continue
			}
			result.Uptime = target
		case models.FastfetchTypePackages:
			var target models.FastfetchPackages
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParsePackages", err)
				continue
			}
			result.Packages = target
		case models.FastfetchTypeShell:
			var target models.FastfetchShell
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseShell", err)
				continue
			}
			result.Shell = target
		case models.FastfetchTypeDisplay:
			var target []models.FastfetchDisplay
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseDisplay", err)
				continue
			}
			result.Display = target
		case models.FastfetchTypeDE:
			var target models.FastfetchDE
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseDE", err)
				continue
			}
			result.DE = target
		case models.FastfetchTypeWM:
			var target models.FastfetchWM
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseWM", err)
				continue
			}
			result.WM = target
		case models.FastfetchTypeCursor:
			var target models.FastfetchCursor
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseCursor", err)
				continue
			}
			result.Cursor = target
		case models.FastfetchTypeTerminal:
			var target models.FastfetchTerminal
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseTerminal", err)
				continue
			}
			result.Terminal = target
		case models.FastfetchTypeTerminalFont:
			// TODO: Check this, got an error "Unknown terminal: go"
			var target models.FastfetchTerminalFont
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseTerminalFont", err)
				continue
			}
			result.TerminalFont = target
		case models.FastfetchTypeCPU:
			var target models.FastfetchCPU
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseCPU", err)
				continue
			}
			result.CPU = target
		case models.FastfetchTypeGPU:
			var target []models.FastfetchGPU
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseGPU", err)
				continue
			}
			result.GPU = target
		case models.FastfetchTypeMemory:
			var target models.FastfetchMemory
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseMemory", err)
				continue
			}
			result.Memory = target
		case models.FastfetchTypeSwap:
			var target []models.FastfetchSwap
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseSwap", err)
				continue
			}
			result.Swap = target
		case models.FastfetchTypeDisk:
			var target []models.FastfetchDisk
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseDisk", err)
				continue
			}
			result.Disk = target
		case models.FastfetchTypeLocalIP:
			var target []models.FastfetchLocalIP
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseLocalIP", err)
				continue
			}
			result.LocalIP = target
		case models.FastfetchTypeBattery:
			var target []models.FastfetchBattery
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseBattery", err)
				continue
			}
			result.Battery = target
		case models.FastfetchTypePowerAdapter:
			var target []models.FastfetchPowerAdapter
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParsePowerAdapter", err)
				continue
			}
			result.PowerAdapter = target
		case models.FastfetchTypeLocale:
			var target string
			if err := json.Unmarshal(*item.Result, &target); err != nil {
				logErrorParse("ParseLocale", err)
				continue
			}
			result.Locale = target
		}
	}

	return &result, nil
}

func NewFastfetchApp() models.FastfetchApp {
	return &fastfetchApp{}
}
