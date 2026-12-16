package emsesp

// entity is the wire type for an entity, as returned by
// GET /api/<device>/<entity> and in GET /api/<device>/entities.
type entity struct {
	Name        string     `json:"name"`
	FullName    string     `json:"fullname"`
	Circuit     string     `json:"circuit"`
	Value       any        `json:"value"` // format depends on boolFormat and enumFormat
	Type        EntityType `json:"type"`
	UOM         string     `json:"uom"`
	Enum        []string   `json:"enum"`
	Min         *float64   `json:"min"`
	Max         *float64   `json:"max"`
	Bool        *bool      `json:"bool"` // EMS devices only
	Index       *int       `json:"index"`
	StateClass  string     `json:"state_class"`
	DeviceClass string     `json:"device_class"`
	Icon        string     `json:"icon"`
	Readable    bool       `json:"readable"`
	Writeable   bool       `json:"writeable"`
	Visible     bool       `json:"visible"`

	// Sensor fields.
	ID       string   `json:"id"`
	GPIO     *int     `json:"gpio"`
	Analog   string   `json:"analog"`
	Offset   *float64 `json:"offset"`
	Factor   *float64 `json:"factor"`
	Start    string   `json:"start"`
	IsSystem bool     `json:"is_system"`
}

func (w *entity) toEntity() Entity {
	e := Entity{
		Name:        w.Name,
		FullName:    w.FullName,
		Circuit:     w.Circuit,
		Type:        w.Type,
		Readable:    w.Readable,
		Writeable:   w.Writeable,
		Visible:     w.Visible,
		StateClass:  w.StateClass,
		DeviceClass: w.DeviceClass,
		Icon:        w.Icon,
	}

	switch w.Type {
	case EntityNumber:
		n := &NumberEntity{Unit: w.UOM}
		if f, ok := w.Value.(float64); ok {
			n.Value = &f
		}
		if w.Min != nil && w.Max != nil {
			n.Range = &Range{Min: *w.Min, Max: *w.Max}
		}
		e.Number = n
	case EntityBoolean:
		b := &BooleanEntity{Value: w.Bool}
		// System entities send a JSON bool in "value" and no "bool".
		if v, ok := w.Value.(bool); ok && b.Value == nil {
			b.Value = &v
		}
		e.Boolean = b
	case EntityEnum:
		e.Enum = &EnumEntity{Options: w.Enum, Index: w.Index}
	case EntityString:
		s := &StringEntity{}
		if v, ok := w.Value.(string); ok {
			s.Value = &v
		}
		e.String = s
	}

	if w.ID != "" || w.GPIO != nil {
		e.Sensor = &SensorDetails{
			ID:       w.ID,
			GPIO:     w.GPIO,
			Analog:   w.Analog,
			Offset:   w.Offset,
			Factor:   w.Factor,
			Start:    w.Start,
			IsSystem: w.IsSystem,
		}
	}
	return e
}
