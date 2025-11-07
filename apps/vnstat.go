package apps

import (
	"context"
	"encoding/json"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/ariefsn/vps/helper"
	"github.com/ariefsn/vps/logger"
	"github.com/ariefsn/vps/models"
)

type vnstatApp struct {
}

// GetVnstatDataStream implements models.VnstatApp.
func (s *vnstatApp) GetVnstatDataStream(ctx context.Context, input models.VnstatStreamInput) (<-chan *models.VnstatStreamResult, error) {
	ch := make(chan *models.VnstatStreamResult)
	interval := 60000
	if input.Interval > 0 {
		interval = input.Interval
	}

	go func() {
		defer close(ch)

		for {
			result := &models.VnstatStreamResult{}
			data, err := s.GetVnstatData(ctx, input.Period, input.InterfaceNames)
			if err != nil {
				logger.Error(err, models.M{"message": "error getting vnstat data", "input": input})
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

func (s *vnstatApp) GetVnstatData(ctx context.Context, period models.Period, interfaces []string) (*models.VnstatResult, error) {
	mode := ""
	modes := map[models.Period]string{
		models.PeriodDay:   "d",
		models.PeriodMonth: "m",
		models.PeriodYear:  "y",
		models.PeriodHour:  "h",
	}
	mode, ok := modes[period]
	if !ok {
		mode = "a"
	}

	cmd := exec.Command("vnstat", "--json", mode)
	output, err := cmd.Output()
	if err != nil {
		logger.Error(err, models.M{
			"service": "GetVnstatData",
			"event":   "excute command",
			"mode":    mode,
			"period":  period,
		})
		return nil, err
	}

	// Parsing JSON output vnstat
	var data *models.Vnstat
	if err := json.Unmarshal(output, &data); err != nil {
		return nil, err
	}

	result := models.VnstatResult{
		VnstatVersion: data.VnstatVersion,
		JSONVersion:   data.JSONVersion,
	}

	interfaceNames := []string{}
	filteredInterfaces := data.Interfaces[:]

	if len(interfaces) > 0 {
		filteredInterfaces = []models.Interface{}
		for _, iface := range data.Interfaces {
			intNames := strings.Join(interfaces, ",")
			if strings.Contains(intNames, iface.Name) {
				filteredInterfaces = append(filteredInterfaces, iface)
			}
			interfaceNames = append(interfaceNames, iface.Name)
		}
	}

	// Build Summary
	estimated := models.EstimatedTraffic{}
	for _, iface := range filteredInterfaces {
		traffic := iface.Traffic
		mTraffic := map[models.Period][]models.Day{
			models.PeriodHour:  traffic.Hour,
			models.PeriodDay:   traffic.Day,
			models.PeriodMonth: traffic.Month,
			models.PeriodYear:  traffic.Year,
		}
		trafficItems := mTraffic[period]

		if len(trafficItems) == 0 {
			continue // skip
		}

		var ifaceTotalRx, ifaceTotalTx float64
		var periodStart, periodEnd, currentTime time.Time

		if period == models.PeriodHour && len(trafficItems) > 24 {
			// Get the last 24 hours
			sort.Slice(trafficItems, func(i, j int) bool {
				return trafficItems[i].Timestamp < trafficItems[j].Timestamp
			})
			trafficItems = trafficItems[len(trafficItems)-24:]
		}

		for iTrfc, trfc := range trafficItems {
			ifaceTotalRx += trfc.Rx
			ifaceTotalTx += trfc.Tx

			// fallback default date
			day := trfc.Date.Day
			if day == 0 {
				day = 1
			}

			trafficItems[iTrfc].AverageRate = helper.CalculateAverageRate(ctx, period, trfc.Date, trfc.Time, trfc.Rx, trfc.Tx)

			if iTrfc == 0 {
				periodStart = time.Unix(int64(iface.Created.Timestamp), 0).In(time.UTC)
			}
			if iTrfc == len(trafficItems)-1 {
				currentTime = time.Unix(int64(iface.Updated.Timestamp), 0).In(time.UTC)
			}
		}

		days := helper.DaysBetween(
			periodStart,
			periodEnd,
		)

		if days <= 0 {
			days = 1
		}

		dailyTxAverage := float64(ifaceTotalTx) / float64(days)
		dailyRxAverage := float64(ifaceTotalRx) / float64(days)
		dailyTotalAverage := float64(ifaceTotalRx+ifaceTotalTx) / float64(days)

		periodEnd = periodStart.AddDate(0, 1, 0)
		if period == models.PeriodYear {
			periodEnd = periodStart.AddDate(1, 0, 0)
		}

		monthlyRxAverage, _ := helper.CalculateEstimate(ifaceTotalRx, periodStart, periodEnd, currentTime)
		monthlyTxAverage, _ := helper.CalculateEstimate(ifaceTotalTx, periodStart, periodEnd, currentTime)
		monthlyTotalAverage, _ := helper.CalculateEstimateTotal(ifaceTotalRx, ifaceTotalTx, periodStart, periodEnd)

		result.Interfaces = append(result.Interfaces, models.InterfaceResult{
			Name:     iface.Name,
			Total:    models.Total{Rx: ifaceTotalRx, Tx: ifaceTotalTx},
			Traffics: trafficItems,
			Average: models.EstimatedTraffic{
				RX:    dailyRxAverage,
				TX:    dailyTxAverage,
				Total: dailyTotalAverage,
			},
			Monthly: models.EstimatedTraffic{
				RX:    monthlyRxAverage,
				TX:    monthlyTxAverage,
				Total: monthlyTotalAverage,
			},
		})

		result.Total.Rx += ifaceTotalRx
		result.Total.Tx += ifaceTotalTx

		estimated.RX += monthlyRxAverage
		estimated.TX += monthlyTxAverage
		estimated.Total += monthlyTotalAverage
	}

	result.InterfaceNames = interfaceNames
	result.Estimated = estimated

	return &result, nil
}

func NewVnstatApp() models.VnstatApp {
	return &vnstatApp{}
}
