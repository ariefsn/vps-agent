package models

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type FastfetchType string

const (
	FastfetchTypeTitle        FastfetchType = "Title"
	FastfetchTypeOS           FastfetchType = "OS"
	FastfetchTypeHost         FastfetchType = "Host"
	FastfetchTypeKernel       FastfetchType = "Kernel"
	FastfetchTypeUptime       FastfetchType = "Uptime"
	FastfetchTypePackages     FastfetchType = "Packages"
	FastfetchTypeShell        FastfetchType = "Shell"
	FastfetchTypeDisplay      FastfetchType = "Display"
	FastfetchTypeDE           FastfetchType = "DE"
	FastfetchTypeWM           FastfetchType = "WM"
	FastfetchTypeWMTheme      FastfetchType = "WMTheme"
	FastfetchTypeCursor       FastfetchType = "Cursor"
	FastfetchTypeTerminal     FastfetchType = "Terminal"
	FastfetchTypeTerminalFont FastfetchType = "TerminalFont"
	FastfetchTypeFont         FastfetchType = "Font"
	FastfetchTypeCPU          FastfetchType = "CPU"
	FastfetchTypeGPU          FastfetchType = "GPU"
	FastfetchTypeMemory       FastfetchType = "Memory"
	FastfetchTypeSwap         FastfetchType = "Swap"
	FastfetchTypeDisk         FastfetchType = "Disk"
	FastfetchTypeLocalIP      FastfetchType = "LocalIp"
	FastfetchTypeBattery      FastfetchType = "Battery"
	FastfetchTypePowerAdapter FastfetchType = "PowerAdapter"
	FastfetchTypeLocale       FastfetchType = "Locale"
)

type FastfetchTime time.Time

func (ft *FastfetchTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		return nil
	}

	layouts := []string{
		time.RFC3339,                   // 2006-01-02T15:04:05Z07:00
		"2006-01-02T15:04:05.000-0700", // 2006-01-02T15:04:05.000+0700
		"2006-01-02T15:04:05-0700",     // 2006-01-02T15:04:05+0700
	}

	var parsed time.Time
	var err error
	for _, layout := range layouts {
		parsed, err = time.Parse(layout, s)
		if err == nil {
			*ft = FastfetchTime(parsed)
			return nil
		}
	}
	return fmt.Errorf("cannot parse FastfetchTime: %s", s)
}

func (ft FastfetchTime) Time() time.Time {
	return time.Time(ft)
}

type FastfetchItem struct {
	Type   FastfetchType    `json:"type"`
	Result *json.RawMessage `json:"result,omitempty"`
	Error  *string          `json:"error,omitempty"`
}

type FastfetchTitle struct {
	UserName     string `json:"userName"`
	FullUserName string `json:"fullUserName"`
	HostName     string `json:"hostName"`
	HomeDir      string `json:"homeDir"`
	ExePath      string `json:"exePath"`
	UserShell    string `json:"userShell"`
}

type FastfetchOS struct {
	BuildID    string `json:"buildID"`
	Codename   string `json:"codename"`
	ID         string `json:"id"`
	IDLike     string `json:"idLike"`
	Name       string `json:"name"`
	PrettyName string `json:"prettyName"`
	Variant    string `json:"variant"`
	VariantID  string `json:"variantID"`
	Version    string `json:"version"`
	VersionID  string `json:"versionID"`
}

type FastfetchHost struct {
	Family  string `json:"family"`
	Name    string `json:"name"`
	Version string `json:"version"`
	SKU     string `json:"sku"`
	Vendor  string `json:"vendor"`
	Serial  string `json:"serial"`
	UUID    string `json:"uuid"`
}

type FastfetchKernel struct {
	Architecture   string `json:"architecture"`
	Name           string `json:"name"`
	Release        string `json:"release"`
	Version        string `json:"version"`
	DisplayVersion string `json:"displayVersion"`
	PageSize       int64  `json:"pageSize"`
}

type FastfetchUptime struct {
	Uptime   int64         `json:"uptime"`
	BootTime FastfetchTime `json:"bootTime"`
}

type FastfetchPackages struct {
	All           int    `json:"all"`
	Brew          int    `json:"brew"`
	BrewCask      int    `json:"brewCask"`
	Macports      int    `json:"macports"`
	DPKG          int    `json:"dpkg"`
	Pacman        int    `json:"pacman"`
	RPM           int    `json:"rpm"`
	Snap          int    `json:"snap"`
	Winget        int    `json:"winget"`
	AmSystem      int    `json:"amSystem"`
	AmUser        int    `json:"amUser"`
	Apk           int    `json:"apk"`
	Choco         int    `json:"choco"`
	Emerge        int    `json:"emerge"`
	Eopkg         int    `json:"eopkg"`
	FlatpakSystem int    `json:"flatpakSystem"`
	FlatpakUser   int    `json:"flatpakUser"`
	GuixSystem    int    `json:"guixSystem"`
	GuixUser      int    `json:"guixUser"`
	GuixHome      int    `json:"guixHome"`
	HpkgSystem    int    `json:"hpkgSystem"`
	HpkgUser      int    `json:"hpkgUser"`
	Linglong      int    `json:"linglong"`
	Mport         int    `json:"mport"`
	NixDefault    int    `json:"nixDefault"`
	NixSystem     int    `json:"nixSystem"`
	NixUser       int    `json:"nixUser"`
	Opkg          int    `json:"opkg"`
	Pacstall      int    `json:"pacstall"`
	Paludis       int    `json:"paludis"`
	Pisi          int    `json:"pisi"`
	Pkg           int    `json:"pkg"`
	Pkgtool       int    `json:"pkgtool"`
	Pkgsrc        int    `json:"pkgsrc"`
	ScoopUser     int    `json:"scoopUser"`
	ScoopGlobal   int    `json:"scoopGlobal"`
	Soar          int    `json:"soar"`
	Sorcery       int    `json:"sorcery"`
	Xbps          int    `json:"xbps"`
	PacmanBranch  string `json:"pacmanBranch"`
}

type FastfetchShell struct {
	Exe         string `json:"exe"`
	ExeName     string `json:"exeName"`
	ExePath     string `json:"exePath"`
	Pid         int    `json:"pid"`
	Ppid        int    `json:"ppid"`
	ProcessName string `json:"processName"`
	PrettyName  string `json:"prettyName"`
	Version     string `json:"version"`
	Tty         int    `json:"tty"`
}

type FastfetchDisplay struct {
	ID              int              `json:"id"`
	Name            string           `json:"name"`
	Primary         bool             `json:"primary"`
	Output          Resolution       `json:"output"`
	Scaled          Resolution       `json:"scaled"`
	Preferred       Resolution       `json:"preferred"`
	Physical        Size             `json:"physical"`
	Rotation        int              `json:"rotation"`
	BitDepth        int              `json:"bitDepth"`
	HDRStatus       *string          `json:"hdrStatus"`
	Type            string           `json:"type"`
	ManufactureDate *ManufactureDate `json:"manufactureDate"`
	Serial          *int             `json:"serial"`
	PlatformAPI     string           `json:"platformApi"`
}

type Resolution struct {
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	RefreshRate float64 `json:"refreshRate"`
}

type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type ManufactureDate struct {
	Year int `json:"year"`
	Week int `json:"week"`
}

type FastfetchDE struct {
	ProcessName string `json:"processName"`
	PrettyName  string `json:"prettyName"`
	Version     string `json:"version"`
}

type FastfetchWM struct {
	ProcessName  string `json:"processName"`
	PrettyName   string `json:"prettyName"`
	ProtocolName string `json:"protocolName"`
	PluginName   string `json:"pluginName"`
	Version      string `json:"version"`
}

type FastfetchCursor struct {
	Theme string `json:"theme"`
	Size  string `json:"size"`
}

type FastfetchTerminal struct {
	ProcessName string `json:"processName"`
	Exe         string `json:"exe"`
	ExeName     string `json:"exeName"`
	ExePath     string `json:"exePath"`
	Pid         int    `json:"pid"`
	Ppid        int    `json:"ppid"`
	PrettyName  string `json:"prettyName"`
	Version     string `json:"version"`
	Tty         string `json:"tty"`
}

type FastfetchTerminalFont struct {
	Font     Font     `json:"font"`
	Fallback Fallback `json:"fallback"`
}

type Font struct {
	Name   string    `json:"name"`
	Size   string    `json:"size"`
	Styles []*string `json:"styles"`
	Pretty string    `json:"pretty"`
}

type Fallback struct {
	Name   string    `json:"name"`
	Size   string    `json:"size"`
	Styles []*string `json:"styles"`
	Pretty string    `json:"pretty"`
}

type FastfetchFont struct {
	Display string   `json:"display"`
	Fonts   []string `json:"fonts"`
}

type FastfetchCPU struct {
	CPU         string    `json:"cpu"`
	Vendor      string    `json:"vendor"`
	Packages    int       `json:"packages"`
	Cores       CoreInfo  `json:"cores"`
	Frequency   Frequency `json:"frequency"`
	CoreTypes   []string  `json:"coreTypes"`
	Temperature *float64  `json:"temperature"`
	March       string    `json:"march"`
}

type CoreInfo struct {
	Physical int `json:"physical"`
	Logical  int `json:"logical"`
	Online   int `json:"online"`
}

type Frequency struct {
	Base int `json:"base"`
	Max  int `json:"max"`
}

type FastfetchGPU struct {
	Index       *int      `json:"index"`
	CoreCount   *int      `json:"coreCount"`
	CoreUsage   *float64  `json:"coreUsage"`
	Memory      GpuMemory `json:"memory"`
	Driver      string    `json:"driver"`
	Name        string    `json:"name"`
	Temperature *float64  `json:"temperature"`
	Type        string    `json:"type"`
	Vendor      string    `json:"vendor"`
	PlatformAPI string    `json:"platformApi"`
	Frequency   *int      `json:"frequency"`
	DeviceID    int64     `json:"deviceId"`
}

type Dedicated struct {
	Total *int64 `json:"total"`
	Used  *int64 `json:"used"`
}

type Shared struct {
	Total *int64 `json:"total"`
	Used  *int64 `json:"used"`
}

type GpuMemory struct {
	Dedicated Dedicated `json:"dedicated"`
	Shared    Shared    `json:"shared"`
	Type      *string   `json:"type"`
}

type FastfetchSwap struct {
	Name  string `json:"name"`
	Used  int64  `json:"used"`
	Total int64  `json:"total"`
}

type Usage struct {
	Available int64 `json:"available"`
	Free      int64 `json:"free"`
	Total     int64 `json:"total"`
	Used      int64 `json:"used"`
}

type FastfetchMemory struct {
	Total int `json:"total"`
	Used  int `json:"used"`
}

type DiskFiles struct {
	Total int `json:"total"`
	Used  int `json:"used"`
}

type FastfetchDisk struct {
	Bytes      Usage         `json:"bytes"`
	Files      DiskFiles     `json:"files"`
	Filesystem string        `json:"filesystem"`
	Mountpoint string        `json:"mountpoint"`
	MountFrom  string        `json:"mountFrom"`
	Name       string        `json:"name"`
	VolumeType []string      `json:"volumeType"`
	CreateTime FastfetchTime `json:"createTime"`
}

type FastfetchLocalIP struct {
	Name         string       `json:"name"`
	DefaultRoute DefaultRoute `json:"defaultRoute"`
	Ipv4         string       `json:"ipv4"`
}

type DefaultRoute struct {
	Ipv4 bool `json:"ipv4"`
}

type FastfetchBattery struct {
	Capacity        float64  `json:"capacity"`
	Manufacturer    string   `json:"manufacturer"`
	ManufactureDate string   `json:"manufactureDate"`
	ModelName       string   `json:"modelName"`
	Status          string   `json:"status"`
	Technology      string   `json:"technology"`
	Serial          string   `json:"serial"`
	Temperature     *float64 `json:"temperature"`
	CycleCount      int      `json:"cycleCount"`
	TimeRemaining   *int     `json:"timeRemaining"`
}

type FastfetchPowerAdapter struct {
	Description  string `json:"description"`
	Manufacturer string `json:"manufacturer"`
	ModelName    string `json:"modelName"`
	Name         string `json:"name"`
	Serial       string `json:"serial"`
	Watts        int    `json:"watts"`
}

type FastfetchResult struct {
	Title        FastfetchTitle          `json:"title"`
	Host         FastfetchHost           `json:"host"`
	Kernel       FastfetchKernel         `json:"kernel"`
	OS           FastfetchOS             `json:"os"`
	Uptime       FastfetchUptime         `json:"uptime"`
	Packages     FastfetchPackages       `json:"packages"`
	Shell        FastfetchShell          `json:"shell"`
	Display      []FastfetchDisplay      `json:"display"`
	DE           FastfetchDE             `json:"de"`
	WM           FastfetchWM             `json:"wm"`
	Cursor       FastfetchCursor         `json:"cursor"`
	Terminal     FastfetchTerminal       `json:"terminal"`
	TerminalFont FastfetchTerminalFont   `json:"terminalFont"`
	Font         FastfetchFont           `json:"font"`
	CPU          FastfetchCPU            `json:"cpu"`
	GPU          []FastfetchGPU          `json:"gpu"`
	Memory       FastfetchMemory         `json:"memory"`
	Swap         []FastfetchSwap         `json:"swap"`
	Disk         []FastfetchDisk         `json:"disk"`
	LocalIP      []FastfetchLocalIP      `json:"localIp"`
	Battery      []FastfetchBattery      `json:"battery"`
	PowerAdapter []FastfetchPowerAdapter `json:"powerAdapter"`
	Locale       string                  `json:"locale"`
}

type FastfetchStreamInput struct {
	Interval int `json:"interval"`
}

type FastfetchStreamResult struct {
	Data    *FastfetchResult `json:"data"`
	Message string           `json:"message"`
}

type FastfetchApp interface {
	GetFastfetchData(ctx context.Context) (*FastfetchResult, error)
	GetFastfetchDataStream(ctx context.Context, input FastfetchStreamInput) (<-chan *FastfetchStreamResult, error)
}
