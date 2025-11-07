package helper

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/ariefsn/vps/models"
)

// CalculateEstimate projects the total data usage for a given period
// based on the current usage so far.
//
// Parameters:
// - dataSoFar: The amount of data (in bytes) used so far.
// - periodStart: The start time of the period (e.g., start of day, start of month).
// - periodEnd: The end time of the period (e.g., end of day, end of month).
// - currentTime: The current time when the estimation is calculated.
//
// Returns:
// - The estimated total data (float64) for the full period.
// - An error if the input is invalid.
func CalculateEstimate(dataSoFar float64, periodStart, periodEnd, currentTime time.Time) (float64, error) {
	// --- Input Validation ---

	// 1. Ensure the period is valid
	if periodEnd.Before(periodStart) || periodEnd.Equal(periodStart) {
		return 0, fmt.Errorf("periodEnd (%v) must be after periodStart (%v)", periodEnd, periodStart)
	}

	// 2. If the current time is *after* the period end,
	//    return the actual data as-is (no estimation needed).
	if currentTime.After(periodEnd) || currentTime.Equal(periodEnd) {
		return float64(dataSoFar), nil
	}

	// 3. If the current time is *before* the period start
	if currentTime.Before(periodStart) {
		// If data already exists, this is a logical error.
		if dataSoFar > 0 {
			return 0, fmt.Errorf("currentTime (%v) cannot be before periodStart (%v) if data already exists", currentTime, periodStart)
		}
		// If no data yet, return 0 as the estimate.
		return 0.0, nil
	}

	// --- Calculation ---

	// Get the total duration of the period in nanoseconds (for precision)
	totalPeriodDuration := float64(periodEnd.Sub(periodStart).Nanoseconds())

	// Get the elapsed duration in nanoseconds
	elapsedDuration := float64(currentTime.Sub(periodStart).Nanoseconds())

	// Avoid division by zero
	if elapsedDuration == 0 {
		// If no time has passed and no data, return 0.
		if dataSoFar == 0 {
			return 0.0, nil
		}
		// If data exists but elapsed time is 0, treat as invalid.
		// However, this should already be handled by the previous validation.
		return 0, fmt.Errorf("elapsed time is zero but data exists")
	}

	fDataSoFar := float64(dataSoFar)

	// Calculate the average usage rate (bytes per nanosecond)
	rate := fDataSoFar / elapsedDuration

	// Extrapolate to the full period
	estimatedTotal := rate * totalPeriodDuration

	return estimatedTotal, nil
}

// CalculateEstimateTotal combines Rx and Tx data and projects total usage
// for a given period using the current time as reference.
func CalculateEstimateTotal(rx, tx float64, periodStart, periodEnd time.Time) (float64, error) {

	// Use time.Now() as the current time
	currentTime := time.Now()

	// Sum rx and tx as dataSoFar
	dataSoFar := rx + tx

	return CalculateEstimate(dataSoFar, periodStart, periodEnd, currentTime)
}

func CalculateAverageRate(ctx context.Context, period models.Period, date models.Date, timeData models.TimeData, rx, tx float64) float64 {
	totalBytes := float64(rx + tx)
	var durationSeconds float64

	switch period {
	case models.PeriodHour:
		// For hourly data, totalBytes represents one hour
		durationSeconds = 3600
	case models.PeriodDay:
		// For daily data, totalBytes covers from 00:00 until current time
		durationSeconds = float64(timeData.Hour*3600 + timeData.Minute*60)
	case models.PeriodMonth:
		// For monthly data, estimate total seconds from day 1 00:00
		// until the current date and time
		daysPassed := date.Day
		if daysPassed == 0 {
			daysPassed = 1
		}
		avgPerDay := float64(rx+tx) / float64(daysPassed)
		daysInMonth := DaysIn(time.Month(date.Month), date.Year)
		durationSeconds = float64(24 * 3600 * daysInMonth)
		totalBytes = avgPerDay * float64(daysInMonth)
	default:
		durationSeconds = 1
	}

	avg := (totalBytes * 8) / durationSeconds // bytes -> bits / sec

	if math.IsNaN(avg) || math.IsInf(avg, 0) {
		return 0
	}

	return avg
}
