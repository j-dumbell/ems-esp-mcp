package emsesp

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Wire types for GET /api/system/info. They mirror the JSON exactly and are
// converted to the exported types by toSystemInfo. Sections without
// durations or timestamps are decoded straight into their exported types.

type systemInfo struct {
	System   systemStatus   `json:"system"`
	Network  NetworkInfo    `json:"network"`
	NTP      ntpInfo        `json:"ntp"`
	AP       APInfo         `json:"ap"`
	MQTT     mqttInfo       `json:"mqtt"`
	Syslog   SyslogInfo     `json:"syslog"`
	Modbus   modbusInfo     `json:"modbus"`
	Sensor   SensorInfo     `json:"sensor"`
	Analog   AnalogInfo     `json:"analog"`
	API      APIInfo        `json:"api"`
	Bus      BusInfo        `json:"bus"`
	Settings systemSettings `json:"settings"`
	Devices  []DeviceInfo   `json:"devices"`
}

type systemStatus struct {
	Version        string   `json:"version"`
	Uptime         string   `json:"uptime"` // "DDD+HH:MM:SS.mmm"
	UptimeSec      int      `json:"uptimeSec"`
	ResetReason    string   `json:"resetReason"`
	Platform       string   `json:"platform"`
	CPUType        string   `json:"cpuType"`
	Arduino        string   `json:"arduino"`
	SDK            string   `json:"sdk"`
	FreeMem        int      `json:"freeMem"`
	MaxAlloc       int      `json:"maxAlloc"`
	MinFree        int      `json:"minFree"`
	FreeCaps       int      `json:"freeCaps"`
	UsedApp        int      `json:"usedApp"`
	FreeApp        int      `json:"freeApp"`
	Partition      string   `json:"partition"`
	FlashChipSize  int      `json:"flash_chip_size"`
	PSRAM          bool     `json:"psram"`
	PSRAMSize      int      `json:"psramSize"`
	FreePSRAM      int      `json:"freePsram"`
	Model          string   `json:"model"`
	Temperature    *float64 `json:"temperature,omitzero"`
	TxPause        bool     `json:"txpause"`
	GPIOsAllowed   string   `json:"gpios_allowed"`   // "2, 4, 5"
	GPIOsInUse     string   `json:"gpios_in_use"`    // "2, 4, 5"
	GPIOsAvailable string   `json:"gpios_available"` // "2, 4, 5"
}

type ntpInfo struct {
	Status    string `json:"NTPstatus"`
	Enabled   bool   `json:"enabled"`
	Server    string `json:"server"`
	TZLabel   string `json:"tzLabel"`
	Timestamp int64  `json:"timestamp"` // Unix seconds
	Status2   string `json:"NTPStatus"` // duplicate of Status
}

type mqttInfo struct {
	Status                string `json:"MQTTStatus"`
	Publishes             int    `json:"MQTTPublishes"`
	Queued                int    `json:"MQTTQueued"`
	PublishFails          int    `json:"MQTTPublishFails"`
	Reconnects            int    `json:"MQTTReconnects"`
	Enabled               bool   `json:"enabled"`
	ClientID              string `json:"clientID"`
	KeepAlive             int    `json:"keepAlive"` // seconds
	CleanSession          bool   `json:"cleanSession"`
	EntityFormat          int    `json:"entityFormat"`
	Base                  string `json:"base"`
	DiscoveryPrefix       string `json:"discoveryPrefix"`
	DiscoveryType         int    `json:"discoveryType"`
	NestedFormat          int    `json:"nestedFormat"`
	HAEnabled             bool   `json:"haEnabled"`
	QoS                   int    `json:"mqttQos"`
	Retain                bool   `json:"mqttRetain"`
	PublishTimeHeartbeat  int    `json:"publishTimeHeartbeat"` // publishTime*: seconds
	PublishTimeBoiler     int    `json:"publishTimeBoiler"`
	PublishTimeThermostat int    `json:"publishTimeThermostat"`
	PublishTimeSolar      int    `json:"publishTimeSolar"`
	PublishTimeMixer      int    `json:"publishTimeMixer"`
	PublishTimeWater      int    `json:"publishTimeWater"`
	PublishTimeOther      int    `json:"publishTimeOther"`
	PublishTimeSensor     int    `json:"publishTimeSensor"`
	PublishSingle         bool   `json:"publishSingle"`
	Publish2Command       bool   `json:"publish2command"`
	SendResponse          bool   `json:"sendResponse"`
}

type modbusInfo struct {
	Enabled    bool `json:"enabled"`
	MaxClients int  `json:"maxClients"`
	Port       int  `json:"port"`
	Timeout    int  `json:"timeout"` // seconds
}

type systemSettings struct {
	BoardProfile        string `json:"boardProfile"`
	Locale              string `json:"locale"`
	TxMode              int    `json:"txMode"`
	EMSBusID            int    `json:"emsBusID"`
	ShowerTimer         bool   `json:"showerTimer"`
	ShowerMinDuration   int    `json:"showerMinDuration"` // seconds
	ShowerAlert         bool   `json:"showerAlert"`
	ShowerAlertColdshot int    `json:"showerAlertColdshot"` // seconds
	ShowerAlertTrigger  int    `json:"showerAlertTrigger"`  // minutes
	PHYType             int    `json:"phyType"`
	EthPower            int    `json:"ethPower"`
	EthPHYAddr          int    `json:"ethPhyAddr"`
	EthClockMode        int    `json:"ethClockMmode"`
	RxGPIO              int    `json:"rxGPIO"`
	TxGPIO              int    `json:"txGPIO"`
	DallasGPIO          int    `json:"dallasGPIO"`
	PButtonGPIO         int    `json:"pbuttonGPIO"`
	LEDGPIO             int    `json:"ledGPIO"`
	LEDType             int    `json:"ledType"`
	HideLED             bool   `json:"hideLed"`
	NoTokenAPI          bool   `json:"noTokenApi"`
	ReadonlyMode        bool   `json:"readonlyMode"`
	Fahrenheit          bool   `json:"fahrenheit"`
	DallasParasite      bool   `json:"dallasParasite"`
	BoolFormat          int    `json:"boolFormat"`
	BoolDashboard       int    `json:"boolDashboard"`
	EnumFormat          int    `json:"enumFormat"`
	AnalogEnabled       bool   `json:"analogEnabled"`
	TelnetEnabled       bool   `json:"telnetEnabled"`
	MaxWebLogBuffer     int    `json:"maxWebLogBuffer"`
	ModbusEnabled       bool   `json:"modbusEnabled"`
	ForceHeatingOff     bool   `json:"forceHeatingOff"`
	DeveloperMode       bool   `json:"developerMode"`
	DisableReset        bool   `json:"disableReset"`
	AutoFwCheck         bool   `json:"autoFwCheck"`
}

func seconds(n int) time.Duration { return time.Duration(n) * time.Second }

// unixTime converts Unix seconds to a UTC time, mapping 0 (not reported) to
// the zero time.
func unixTime(sec int64) time.Time {
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0).UTC()
}

// gpioList parses a comma-separated list of GPIO numbers, such as "2, 4, 5".
func gpioList(field, s string) ([]int, error) {
	var gpios []int
	for p := range strings.SplitSeq(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("emsesp: invalid GPIO %q in %s", p, field)
		}
		gpios = append(gpios, n)
	}
	return gpios, nil
}

func (r *systemInfo) toSystemInfo() (*SystemInfo, error) {
	s, n, m, mb, st := &r.System, &r.NTP, &r.MQTT, &r.Modbus, &r.Settings

	allowed, err := gpioList("gpios_allowed", s.GPIOsAllowed)
	if err != nil {
		return nil, err
	}
	inUse, err := gpioList("gpios_in_use", s.GPIOsInUse)
	if err != nil {
		return nil, err
	}
	available, err := gpioList("gpios_available", s.GPIOsAvailable)
	if err != nil {
		return nil, err
	}

	return &SystemInfo{
		System: SystemStatus{
			Version:        s.Version,
			Uptime:         seconds(s.UptimeSec),
			ResetReason:    s.ResetReason,
			Platform:       s.Platform,
			CPUType:        s.CPUType,
			Arduino:        s.Arduino,
			SDK:            s.SDK,
			FreeMem:        s.FreeMem,
			MaxAlloc:       s.MaxAlloc,
			MinFree:        s.MinFree,
			FreeCaps:       s.FreeCaps,
			UsedApp:        s.UsedApp,
			FreeApp:        s.FreeApp,
			Partition:      s.Partition,
			FlashChipSize:  s.FlashChipSize,
			PSRAM:          s.PSRAM,
			PSRAMSize:      s.PSRAMSize,
			FreePSRAM:      s.FreePSRAM,
			Model:          s.Model,
			Temperature:    s.Temperature,
			TxPause:        s.TxPause,
			GPIOsAllowed:   allowed,
			GPIOsInUse:     inUse,
			GPIOsAvailable: available,
		},
		Network: r.Network,
		NTP: NTPInfo{
			Connected: n.Status == "connected",
			Enabled:   n.Enabled,
			Server:    n.Server,
			TZLabel:   n.TZLabel,
			Time:      unixTime(n.Timestamp),
		},
		AP: r.AP,
		MQTT: MQTTInfo{
			Connected:             m.Status == "connected",
			Publishes:             m.Publishes,
			Queued:                m.Queued,
			PublishFails:          m.PublishFails,
			Reconnects:            m.Reconnects,
			Enabled:               m.Enabled,
			ClientID:              m.ClientID,
			KeepAlive:             seconds(m.KeepAlive),
			CleanSession:          m.CleanSession,
			EntityFormat:          m.EntityFormat,
			Base:                  m.Base,
			DiscoveryPrefix:       m.DiscoveryPrefix,
			DiscoveryType:         m.DiscoveryType,
			NestedFormat:          m.NestedFormat,
			HAEnabled:             m.HAEnabled,
			QoS:                   m.QoS,
			Retain:                m.Retain,
			PublishTimeHeartbeat:  seconds(m.PublishTimeHeartbeat),
			PublishTimeBoiler:     seconds(m.PublishTimeBoiler),
			PublishTimeThermostat: seconds(m.PublishTimeThermostat),
			PublishTimeSolar:      seconds(m.PublishTimeSolar),
			PublishTimeMixer:      seconds(m.PublishTimeMixer),
			PublishTimeWater:      seconds(m.PublishTimeWater),
			PublishTimeOther:      seconds(m.PublishTimeOther),
			PublishTimeSensor:     seconds(m.PublishTimeSensor),
			PublishSingle:         m.PublishSingle,
			Publish2Command:       m.Publish2Command,
			SendResponse:          m.SendResponse,
		},
		Syslog: r.Syslog,
		Modbus: ModbusInfo{
			Enabled:    mb.Enabled,
			MaxClients: mb.MaxClients,
			Port:       mb.Port,
			Timeout:    seconds(mb.Timeout),
		},
		Sensor: r.Sensor,
		Analog: r.Analog,
		API:    r.API,
		Bus:    r.Bus,
		Settings: SystemSettings{
			BoardProfile:        st.BoardProfile,
			Locale:              st.Locale,
			TxMode:              st.TxMode,
			EMSBusID:            st.EMSBusID,
			ShowerTimer:         st.ShowerTimer,
			ShowerMinDuration:   seconds(st.ShowerMinDuration),
			ShowerAlert:         st.ShowerAlert,
			ShowerAlertColdshot: seconds(st.ShowerAlertColdshot),
			ShowerAlertTrigger:  time.Duration(st.ShowerAlertTrigger) * time.Minute,
			PHYType:             st.PHYType,
			EthPower:            st.EthPower,
			EthPHYAddr:          st.EthPHYAddr,
			EthClockMode:        st.EthClockMode,
			RxGPIO:              st.RxGPIO,
			TxGPIO:              st.TxGPIO,
			DallasGPIO:          st.DallasGPIO,
			PButtonGPIO:         st.PButtonGPIO,
			LEDGPIO:             st.LEDGPIO,
			LEDType:             st.LEDType,
			HideLED:             st.HideLED,
			NoTokenAPI:          st.NoTokenAPI,
			ReadonlyMode:        st.ReadonlyMode,
			Fahrenheit:          st.Fahrenheit,
			DallasParasite:      st.DallasParasite,
			BoolFormat:          st.BoolFormat,
			BoolDashboard:       st.BoolDashboard,
			EnumFormat:          st.EnumFormat,
			AnalogEnabled:       st.AnalogEnabled,
			TelnetEnabled:       st.TelnetEnabled,
			MaxWebLogBuffer:     st.MaxWebLogBuffer,
			ModbusEnabled:       st.ModbusEnabled,
			ForceHeatingOff:     st.ForceHeatingOff,
			DeveloperMode:       st.DeveloperMode,
			DisableReset:        st.DisableReset,
			AutoFwCheck:         st.AutoFwCheck,
		},
		Devices: r.Devices,
	}, nil
}
