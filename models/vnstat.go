package models

import "context"

type Period string

const (
	PeriodHour  Period = "HOUR"
	PeriodDay   Period = "DAY"
	PeriodMonth Period = "MONTH"
	PeriodYear  Period = "YEAR"
)

type InterfaceResult struct {
	Name     string           `json:"name"`
	Total    Total            `json:"total"`
	Average  EstimatedTraffic `json:"average"`
	Monthly  EstimatedTraffic `json:"monthly"`
	Traffics []Day            `json:"traffics"`
}

type VnstatResult struct {
	VnstatVersion  string            `json:"vnstatversion"`
	JSONVersion    string            `json:"jsonversion"`
	Total          Total             `json:"total"`
	Estimated      EstimatedTraffic  `json:"estimated"`
	InterfaceNames []string          `json:"interfaceNames"`
	Interfaces     []InterfaceResult `json:"interfaces"`
}

type Vnstat struct {
	VnstatVersion string      `json:"vnstatversion"`
	JSONVersion   string      `json:"jsonversion"`
	Interfaces    []Interface `json:"interfaces"`
}

type Interface struct {
	Name    string  `json:"name"`
	Alias   string  `json:"alias"`
	Created Created `json:"created"`
	Updated Updated `json:"updated"`
	Traffic Traffic `json:"traffic"`
}

type Created struct {
	Date      Date `json:"date"`
	Timestamp int  `json:"timestamp"`
}

type Updated struct {
	Date      Date     `json:"date"`
	Time      TimeData `json:"time"`
	Timestamp int      `json:"timestamp"`
}

type Date struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type TimeData struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

type Traffic struct {
	Total      Total        `json:"total"`
	FiveMinute []FiveMinute `json:"fiveminute"`
	Hour       []Day        `json:"hour"`
	Day        []Day        `json:"day"`
	Month      []Day        `json:"month"`
	Top        []Day        `json:"top"`
	Year       []Day        `json:"year"`
}

type Total struct {
	Rx float64 `json:"rx"`
	Tx float64 `json:"tx"`
}

type FiveMinute struct {
	ID        int      `json:"id"`
	Date      Date     `json:"date"`
	Time      TimeData `json:"time"`
	Timestamp int      `json:"timestamp"`
	Rx        float64  `json:"rx"`
	Tx        float64  `json:"tx"`
}

type Day struct {
	ID          int      `json:"id,omitempty"`
	Date        Date     `json:"date"`
	Timestamp   int      `json:"timestamp,omitempty"`
	Rx          float64  `json:"rx"`
	Tx          float64  `json:"tx"`
	Time        TimeData `json:"time,omitempty"`
	AverageRate float64  `json:"averageRate"`
}

type EstimatedTraffic struct {
	RX    float64 `json:"rx"`
	TX    float64 `json:"tx"`
	Total float64 `json:"total"`
}

type VnstatInput struct {
	Period         Period   `json:"period"`
	InterfaceNames []string `json:"interfaceNames"`
}

type VnstatStreamInput struct {
	Period         Period   `json:"period"`
	Interval       int      `json:"interval"`
	InterfaceNames []string `json:"interfaceNames"`
}

type VnstatStreamResult struct {
	Data    *VnstatResult `json:"data"`
	Message string        `json:"message"`
}

type VnstatApp interface {
	GetVnstatData(ctx context.Context, period Period, interfaceNames []string) (*VnstatResult, error)
	GetVnstatDataStream(ctx context.Context, input VnstatStreamInput) (<-chan *VnstatStreamResult, error)
}
