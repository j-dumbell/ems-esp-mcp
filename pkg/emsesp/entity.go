package emsesp

import "time"

// Entity is an entity's metadata and current value.
//
// The kind field matching Type (Number, Boolean, Enum or String) is set and
// the others are nil. Entities of type [EntityCommand] set none.
type Entity struct {
	Name      string     `json:"name"`
	FullName  string     `json:"fullName,omitzero"`
	Circuit   string     `json:"circuit,omitzero"` // such as "hc1"; "" if none
	Type      EntityType `json:"type"`
	Readable  bool       `json:"readable"`
	Writeable bool       `json:"writeable"`
	Visible   bool       `json:"visible"`

	// Home Assistant metadata.
	StateClass  string `json:"stateClass,omitzero"`
	DeviceClass string `json:"deviceClass,omitzero"`
	Icon        string `json:"icon,omitzero"`

	Number  *NumberEntity  `json:"number,omitzero"`
	Boolean *BooleanEntity `json:"boolean,omitzero"`
	Enum    *EnumEntity    `json:"enum,omitzero"`
	String  *StringEntity  `json:"string,omitzero"`

	// Sensor is set for temperature and analog sensor entities.
	Sensor *SensorDetails `json:"sensor,omitzero"`
}

// NumberEntity holds the fields of a number entity.
type NumberEntity struct {
	Value *float64 `json:"value,omitzero"` // nil if there is no value
	Unit  string   `json:"unit,omitzero"`  // such as "°C", "bar" or "min"
	Range *Range   `json:"range,omitzero"` // set if writeable
}

// Duration returns Value as a duration if Unit is "s", "min" or "h".
func (n *NumberEntity) Duration() (time.Duration, bool) {
	if n == nil || n.Value == nil {
		return 0, false
	}
	var unit time.Duration
	switch n.Unit {
	case "s":
		unit = time.Second
	case "min":
		unit = time.Minute
	case "h":
		unit = time.Hour
	default:
		return 0, false
	}
	return time.Duration(*n.Value * float64(unit)), true
}

// Range is the inclusive range of values a number entity accepts.
type Range struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// BooleanEntity holds the fields of a boolean entity.
type BooleanEntity struct {
	Value *bool `json:"value,omitzero"` // nil if there is no value
}

// EnumEntity holds the fields of an enum entity.
type EnumEntity struct {
	Options []string `json:"options"`
	Index   *int     `json:"index,omitzero"` // index into Options; nil if there is no value
}

// Label returns the selected option, or "" if there is no value.
func (e *EnumEntity) Label() string {
	if e == nil || e.Index == nil || *e.Index < 0 || *e.Index >= len(e.Options) {
		return ""
	}
	return e.Options[*e.Index]
}

// StringEntity holds the fields of a string entity.
type StringEntity struct {
	Value *string `json:"value,omitzero"` // nil if there is no value
}

// SensorDetails holds the fields of temperature and analog sensor entities.
type SensorDetails struct {
	ID       string   `json:"id,omitzero"`     // temperature sensor ID
	GPIO     *int     `json:"gpio,omitzero"`   // analog sensor pin
	Analog   string   `json:"analog,omitzero"` // analog sensor mode, such as "adc"
	Offset   *float64 `json:"offset,omitzero"`
	Factor   *float64 `json:"factor,omitzero"`
	Start    string   `json:"start,omitzero"` // digital output start state: "0", "1" or "?"
	IsSystem bool     `json:"isSystem"`       // built into the gateway
}
