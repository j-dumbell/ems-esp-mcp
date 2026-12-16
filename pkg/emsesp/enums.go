package emsesp

// Enum types hold the JSON string as sent, so values added by newer firmware
// still decode.

// NetworkType is the gateway's network connection.
type NetworkType string

const (
	NetworkNone     NetworkType = "" // not connected
	NetworkWiFi     NetworkType = "WiFi"
	NetworkEthernet NetworkType = "Ethernet"
)

// ProvisionMode is when the gateway starts its access point.
type ProvisionMode string

const (
	ProvisionAlways       ProvisionMode = "always"
	ProvisionDisconnected ProvisionMode = "disconnected"
	ProvisionNever        ProvisionMode = "never"
)

// APSecurity is the access point security.
type APSecurity string

const (
	APSecurityWPA2 APSecurity = "wpa2"
	APSecurityOpen APSecurity = "open"
)

// BusStatus is the EMS bus connection status.
type BusStatus string

const (
	BusConnected    BusStatus = "connected"
	BusDisconnected BusStatus = "disconnected"
	BusUnknown      BusStatus = "unknown"
	// BusTxIssues means connected, but sending telegrams is failing.
	BusTxIssues BusStatus = "connected, tx issues - try a different Tx Mode"
)

// BusProtocol is the EMS bus protocol.
type BusProtocol string

const (
	BusProtocolHT3     BusProtocol = "HT3"
	BusProtocolBuderus BusProtocol = "Buderus"
)

// SyslogLevel is a syslog severity level.
type SyslogLevel string

const (
	SyslogLevelOff    SyslogLevel = "off"
	SyslogLevelEmerg  SyslogLevel = "emerg"
	SyslogLevelAlert  SyslogLevel = "alert"
	SyslogLevelCrit   SyslogLevel = "crit"
	SyslogLevelError  SyslogLevel = "error"
	SyslogLevelWarn   SyslogLevel = "warn"
	SyslogLevelNotice SyslogLevel = "notice"
	SyslogLevelInfo   SyslogLevel = "info"
	SyslogLevelDebug  SyslogLevel = "debug"
	SyslogLevelTrace  SyslogLevel = "trace"
	SyslogLevelAll    SyslogLevel = "all"
)

// EntityType is the type of an entity's value. For types other than these the
// gateway sends "unknown" in its configured language.
type EntityType string

const (
	EntityNumber  EntityType = "number"
	EntityBoolean EntityType = "boolean"
	EntityEnum    EntityType = "enum"
	EntityString  EntityType = "string"
	EntityCommand EntityType = "command" // a command with no options or range
)
