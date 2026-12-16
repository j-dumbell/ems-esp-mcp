package emsesp

import (
	"context"
	"errors"
	"strings"
)

// Errors returned for empty arguments.
var (
	ErrEmptyDevice    = errors.New("emsesp: device name is empty")
	ErrEmptyEntity    = errors.New("emsesp: entity name is empty")
	ErrEmptyAttribute = errors.New("emsesp: attribute name is empty")
)

// SystemInfo returns the gateway status (GET /api/system/info).
func (c *Client) SystemInfo(ctx context.Context) (*SystemInfo, error) {
	var info systemInfo
	if err := c.getJSON(ctx, &info, DeviceSystem, "info"); err != nil {
		return nil, err
	}
	return info.toSystemInfo()
}

// Values returns a device's values keyed by entity name (GET /api/<device>/values).
// A value is a string, float64 or bool, or a map[string]any of values for
// entities grouped by circuit, such as "hc1". The type of a value depends on
// the gateway's boolFormat and enumFormat settings; [Client.Entities] has
// values that do not.
func (c *Client) Values(ctx context.Context, device string) (map[string]any, error) {
	return c.values(ctx, device, "values")
}

// Info returns a device's values keyed by "full name (name)" (GET /api/<device>/info).
// Values are as for [Client.Values], except that durations are text.
func (c *Client) Info(ctx context.Context, device string) (map[string]any, error) {
	return c.values(ctx, device, "info")
}

func (c *Client) values(ctx context.Context, device, command string) (map[string]any, error) {
	if strings.TrimSpace(device) == "" {
		return nil, ErrEmptyDevice
	}
	var v map[string]any
	if err := c.getJSON(ctx, &v, device, command); err != nil {
		return nil, err
	}
	return v, nil
}

// Commands returns a device's commands and their descriptions
// (GET /api/<device>/commands).
func (c *Client) Commands(ctx context.Context, device string) (map[string]string, error) {
	if strings.TrimSpace(device) == "" {
		return nil, ErrEmptyDevice
	}
	var cmds map[string]string
	if err := c.getJSON(ctx, &cmds, device, "commands"); err != nil {
		return nil, err
	}
	return cmds, nil
}

// Entities returns a device's enabled entities (GET /api/<device>/entities).
// Keys are "<circuit>.<name>" for entities on a circuit, otherwise "<name>".
func (c *Client) Entities(ctx context.Context, device string) (map[string]Entity, error) {
	if strings.TrimSpace(device) == "" {
		return nil, ErrEmptyDevice
	}
	var wire map[string]entity
	if err := c.getJSON(ctx, &wire, device, "entities"); err != nil {
		return nil, err
	}
	ents := make(map[string]Entity, len(wire))
	for k, w := range wire {
		ents[k] = w.toEntity()
	}
	return ents, nil
}

// Entity returns a single entity (GET /api/<device>/<entity>).
// Entities on a circuit are named "<circuit>/<name>", such as "hc1/seltemp".
func (c *Client) Entity(ctx context.Context, device, name string) (*Entity, error) {
	if strings.TrimSpace(device) == "" {
		return nil, ErrEmptyDevice
	}
	if strings.TrimSpace(name) == "" {
		return nil, ErrEmptyEntity
	}
	var w entity
	if err := c.getJSON(ctx, &w, device, name); err != nil {
		return nil, err
	}
	e := w.toEntity()
	return &e, nil
}

// EntityAttribute returns an entity attribute, such as "value", as plain text
// (GET /api/<device>/<entity>/<attribute>).
func (c *Client) EntityAttribute(ctx context.Context, device, name, attribute string) (string, error) {
	if strings.TrimSpace(device) == "" {
		return "", ErrEmptyDevice
	}
	if strings.TrimSpace(name) == "" {
		return "", ErrEmptyEntity
	}
	if strings.TrimSpace(attribute) == "" {
		return "", ErrEmptyAttribute
	}
	body, err := c.get(ctx, device, name, attribute)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
