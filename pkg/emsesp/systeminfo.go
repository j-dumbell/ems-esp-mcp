package emsesp

import "time"

// SystemInfo is the gateway status returned by GET /api/system/info.
//
// Fields follow firmware 3.9.1 (System::command_info). Fields the gateway
// omits are left at their zero value; comments note when that happens.
type SystemInfo struct {
	System   SystemStatus
	Network  NetworkInfo
	NTP      NTPInfo
	AP       APInfo
	MQTT     MQTTInfo
	Syslog   SyslogInfo
	Modbus   ModbusInfo
	Sensor   SensorInfo
	Analog   AnalogInfo
	API      APIInfo
	Bus      BusInfo
	Settings SystemSettings
	Devices  []DeviceInfo
}

// SystemStatus is the firmware and hardware status. Memory sizes are in KB.
type SystemStatus struct {
	Version       string
	Uptime        time.Duration
	ResetReason   string
	Platform      string
	CPUType       string
	Arduino       string
	SDK           string
	FreeMem       int
	MaxAlloc      int
	MinFree       int
	FreeCaps      int
	UsedApp       int
	FreeApp       int
	Partition     string
	FlashChipSize int
	PSRAM         bool
	PSRAMSize     int // set if PSRAM
	FreePSRAM     int // set if PSRAM
	Model         string
	// Temperature is the CPU temperature in °C, reported by ESP32-S2/S3/C3 only.
	Temperature    *float64
	TxPause        bool
	GPIOsAllowed   []int
	GPIOsInUse     []int
	GPIOsAvailable []int
}

// NetworkInfo is the network status.
type NetworkInfo struct {
	Network        NetworkType `json:"network"`
	Hostname       string      `json:"hostname"`       // set if connected
	RSSI           int         `json:"RSSI"`           // set on WiFi
	WiFiReconnects int         `json:"WIFIReconnects"` // set on WiFi
	// BSSID is "set" if a BSSID is configured, otherwise "".
	BSSID          string `json:"BSSID"`
	TxPowerSetting int    `json:"TxPowerSetting"`
	StaticIP       bool   `json:"staticIP"`
	LowBandwidth   bool   `json:"lowBandwidth"`
	DisableSleep   bool   `json:"disableSleep"`
	EnableMDNS     bool   `json:"enableMDNS"`
	EnableCORS     bool   `json:"enableCORS"`
	CORSOrigin     string `json:"CORSOrigin"` // set if EnableCORS
}

// NTPInfo is the time sync status.
type NTPInfo struct {
	Connected bool
	Enabled   bool
	Server    string
	TZLabel   string
	Time      time.Time // gateway clock, UTC; zero if not reported
}

// APInfo is the access point configuration.
type APInfo struct {
	ProvisionMode ProvisionMode `json:"provisionMode"`
	SSID          string        `json:"ssid"`
	Security      APSecurity    `json:"security"`
	Channel       int           `json:"channel"`
	SSIDHidden    bool          `json:"ssidHidden"`
	MaxClients    int           `json:"maxClients"`
	LocalIP       string        `json:"localIP"`
	GatewayIP     string        `json:"gatewayIP"`
	SubnetMask    string        `json:"subnetMask"`
}

// MQTTInfo is the MQTT status and configuration. Publishes, Queued,
// PublishFails and Reconnects are set if Enabled.
type MQTTInfo struct {
	Connected             bool
	Publishes             int
	Queued                int
	PublishFails          int
	Reconnects            int
	Enabled               bool
	ClientID              string
	KeepAlive             time.Duration
	CleanSession          bool
	EntityFormat          int
	Base                  string
	DiscoveryPrefix       string
	DiscoveryType         int
	NestedFormat          int
	HAEnabled             bool
	QoS                   int
	Retain                bool
	PublishTimeHeartbeat  time.Duration
	PublishTimeBoiler     time.Duration
	PublishTimeThermostat time.Duration
	PublishTimeSolar      time.Duration
	PublishTimeMixer      time.Duration
	PublishTimeWater      time.Duration
	PublishTimeOther      time.Duration
	PublishTimeSensor     time.Duration
	PublishSingle         bool
	Publish2Command       bool
	SendResponse          bool
}

// SyslogInfo is the syslog status. Fields other than Enabled are set if Enabled.
type SyslogInfo struct {
	Enabled bool        `json:"enabled"`
	Started bool        `json:"syslogStarted"`
	Level   SyslogLevel `json:"syslogLevel"`
	IP      string      `json:"syslogIP"`
	Queue   int         `json:"syslogQueue"`
}

// ModbusInfo is the Modbus status. Fields other than Enabled are set if Enabled.
type ModbusInfo struct {
	Enabled    bool
	MaxClients int
	Port       int
	Timeout    time.Duration
}

// SensorInfo is the temperature sensor status. It is empty if temperature
// sensors are disabled.
type SensorInfo struct {
	TemperatureSensors     int `json:"temperatureSensors"`
	TemperatureSensorReads int `json:"temperatureSensorReads"`
	TemperatureSensorFails int `json:"temperatureSensorFails"`
}

// AnalogInfo is the analog sensor status. Fields other than Enabled are set
// if Enabled.
type AnalogInfo struct {
	Enabled           bool `json:"enabled"`
	AnalogSensors     int  `json:"analogSensors"`
	AnalogSensorReads int  `json:"analogSensorReads"`
	AnalogSensorFails int  `json:"analogSensorFails"`
}

// APIInfo is the API call counters.
type APIInfo struct {
	Calls int `json:"APICalls"`
	Fails int `json:"APIFails"`
}

// BusInfo is the EMS bus status.
type BusInfo struct {
	Status              BusStatus   `json:"busStatus"`
	Protocol            BusProtocol `json:"busProtocol"`
	TelegramsReceived   int         `json:"busTelegramsReceived"`
	Reads               int         `json:"busReads"`
	Writes              int         `json:"busWrites"`
	IncompleteTelegrams int         `json:"busIncompleteTelegrams"`
	ReadsFailed         int         `json:"busReadsFailed"`
	WritesFailed        int         `json:"busWritesFailed"`
	RxLineQuality       int         `json:"busRxLineQuality"` // percent
	TxLineQuality       int         `json:"busTxLineQuality"` // percent
}

// SystemSettings is the gateway configuration.
type SystemSettings struct {
	BoardProfile      string
	Locale            string
	TxMode            int
	EMSBusID          int
	ShowerTimer       bool
	ShowerMinDuration time.Duration
	ShowerAlert       bool

	// Set if ShowerAlert.
	ShowerAlertColdshot time.Duration
	ShowerAlertTrigger  time.Duration

	// Set if BoardProfile is "CUSTOM"; the eth fields also need an Ethernet PHY.
	PHYType      int
	EthPower     int // -1 if unused
	EthPHYAddr   int
	EthClockMode int
	RxGPIO       int
	TxGPIO       int
	DallasGPIO   int
	PButtonGPIO  int
	LEDGPIO      int
	LEDType      int

	HideLED         bool
	NoTokenAPI      bool
	ReadonlyMode    bool
	Fahrenheit      bool
	DallasParasite  bool
	BoolFormat      int
	BoolDashboard   int
	EnumFormat      int
	AnalogEnabled   bool
	TelnetEnabled   bool
	MaxWebLogBuffer int
	ModbusEnabled   bool
	ForceHeatingOff bool
	DeveloperMode   bool
	DisableReset    bool
	AutoFwCheck     bool
}

// DeviceInfo describes a device detected by the gateway. Virtual devices
// (temperaturesensor, analogsensor, scheduler, commands, custom) set only
// Type, Name and Entities.
type DeviceInfo struct {
	Type      string `json:"type"` // device name used in API paths
	Name      string `json:"name"`
	DeviceID  string `json:"deviceID"` // hex, such as "0x08"
	ProductID int    `json:"productID"`
	Brand     string `json:"brand"`
	Version   string `json:"version"`
	Entities  int    `json:"entities"`

	// Telegram type IDs as space-separated hex, each set only if non-empty.
	HandlersReceived string `json:"handlersReceived"`
	HandlersFetched  string `json:"handlersFetched"`
	HandlersPending  string `json:"handlersPending"`
	HandlersIgnored  string `json:"handlersIgnored"`
}
