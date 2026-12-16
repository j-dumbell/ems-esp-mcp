//go:build integration

// Integration tests against a real EMS-ESP gateway. Run with:
//
//	go test -tags integration ./pkg/emsesp
//
// EMSESP_URL overrides the gateway URL; EMSESP_TOKEN sets an API key.
package emsesp

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const defaultURL = "http://10.10.50.127"

// devices lists device names expected on the test gateway.
var devices = []string{
	DeviceSystem,
	DeviceBoiler,
	DeviceThermostat,
	DeviceTemperatureSensor,
	DeviceAnalogSensor,
}

func newIntegrationClient(t *testing.T) *Client {
	t.Helper()
	var opts []Option
	if tok := os.Getenv("EMSESP_TOKEN"); tok != "" {
		opts = append(opts, WithToken(tok))
	}
	c, err := NewClient(cmp.Or(os.Getenv("EMSESP_URL"), defaultURL), opts...)
	require.NoError(t, err)
	return c
}

func TestSystemInfo(t *testing.T) {
	info, err := newIntegrationClient(t).SystemInfo(t.Context())
	require.NoError(t, err)

	assert.NotEmpty(t, info.System.Version)
	assert.Greater(t, info.System.Uptime, time.Minute)
	assert.NotEmpty(t, info.System.GPIOsAllowed)
	assert.Subset(t, info.System.GPIOsAllowed, info.System.GPIOsAvailable)
	assert.Positive(t, info.MQTT.KeepAlive)
	assert.Positive(t, info.MQTT.PublishTimeHeartbeat)
	assert.Positive(t, info.Settings.ShowerMinDuration)
	if info.NTP.Enabled {
		assert.WithinDuration(t, time.Now(), info.NTP.Time, time.Hour)
	}
	assert.Contains(t, []NetworkType{NetworkWiFi, NetworkEthernet}, info.Network.Network)
	assert.Contains(t, []ProvisionMode{ProvisionAlways, ProvisionDisconnected, ProvisionNever}, info.AP.ProvisionMode)
	assert.Contains(t, []APSecurity{APSecurityWPA2, APSecurityOpen}, info.AP.Security)
	if info.MQTT.Enabled {
		assert.True(t, info.MQTT.Connected)
	}
	assert.Contains(t, []BusStatus{BusConnected, BusDisconnected, BusUnknown, BusTxIssues}, info.Bus.Status)
	assert.Contains(t, []BusProtocol{BusProtocolHT3, BusProtocolBuderus}, info.Bus.Protocol)
	assert.NotEmpty(t, info.Settings.BoardProfile)

	var types []string
	for _, d := range info.Devices {
		assert.NotEmpty(t, d.Type, "device %+v", d)
		assert.NotEmpty(t, d.Name, "device %+v", d)
		types = append(types, d.Type)
	}
	assert.Contains(t, types, DeviceBoiler)
	assert.Contains(t, types, DeviceThermostat)
}

// TestSystemInfoSchema checks that the systemInfo wire type captures every
// field the gateway sends, with the same value.
func TestSystemInfoSchema(t *testing.T) {
	body, err := newIntegrationClient(t).get(t.Context(), DeviceSystem, "info")
	require.NoError(t, err)
	assertRoundTrip[systemInfo](t, body)
}

// assertRoundTrip checks that decoding body into T and encoding it again
// keeps every field in body, with the same value.
func assertRoundTrip[T any](t *testing.T, body []byte) {
	t.Helper()
	var raw any
	require.NoError(t, json.Unmarshal(body, &raw))

	var decoded T
	require.NoError(t, json.Unmarshal(body, &decoded))
	encoded, err := json.Marshal(decoded)
	require.NoError(t, err)
	var roundTrip any
	require.NoError(t, json.Unmarshal(encoded, &roundTrip))

	var check func(path string, want, got any)
	check = func(path string, want, got any) {
		switch w := want.(type) {
		case map[string]any:
			g, ok := got.(map[string]any)
			if !assert.True(t, ok, "%s: got %T, want object", path, got) {
				return
			}
			for k, v := range w {
				p := strings.TrimPrefix(path+"."+k, ".")
				if assert.Contains(t, g, k, "%s not mapped", p) {
					check(p, v, g[k])
				}
			}
		case []any:
			g, ok := got.([]any)
			if assert.True(t, ok, "%s: got %T, want array", path, got) && assert.Len(t, g, len(w), path) {
				for i := range w {
					check(fmt.Sprintf("%s[%d]", path, i), w[i], g[i])
				}
			}
		default:
			assert.Equal(t, want, got, path)
		}
	}
	check("", raw, roundTrip)
}

func TestValues(t *testing.T) {
	c := newIntegrationClient(t)
	for _, dev := range devices {
		t.Run(dev, func(t *testing.T) {
			v, err := c.Values(t.Context(), dev)
			require.NoError(t, err)
			assert.NotEmpty(t, v)
		})
	}

	v, err := c.Values(t.Context(), DeviceThermostat)
	require.NoError(t, err)
	require.IsType(t, map[string]any{}, v["hc1"])
	assert.Contains(t, v["hc1"], "seltemp")
}

func TestInfo(t *testing.T) {
	c := newIntegrationClient(t)
	for _, dev := range devices {
		t.Run(dev, func(t *testing.T) {
			v, err := c.Info(t.Context(), dev)
			require.NoError(t, err)
			assert.NotEmpty(t, v)
		})
	}

	v, err := c.Info(t.Context(), DeviceBoiler)
	require.NoError(t, err)
	assert.IsType(t, float64(0), v["current flow temperature (curflowtemp)"])
}

func TestCommands(t *testing.T) {
	c := newIntegrationClient(t)
	for _, dev := range devices {
		t.Run(dev, func(t *testing.T) {
			cmds, err := c.Commands(t.Context(), dev)
			require.NoError(t, err)
			for _, want := range []string{"info", "values", "commands", "entities"} {
				assert.NotEmpty(t, cmds[want], "command %q", want)
			}
		})
	}
}

func TestEntities(t *testing.T) {
	c := newIntegrationClient(t)
	for _, dev := range devices {
		t.Run(dev, func(t *testing.T) {
			ents, err := c.Entities(t.Context(), dev)
			require.NoError(t, err)
			require.NotEmpty(t, ents)
			for key, e := range ents {
				assert.NotEmpty(t, e.Name, "entity %s", key)
				assertKind(t, key, e)
			}
		})
	}

	ents, err := c.Entities(t.Context(), DeviceThermostat)
	require.NoError(t, err)
	require.Contains(t, ents, "hc1.seltemp")
	assert.Equal(t, "hc1", ents["hc1.seltemp"].Circuit)
}

// TestEntitiesSchema checks that the entity wire type captures every field
// the gateway sends, with the same value.
func TestEntitiesSchema(t *testing.T) {
	c := newIntegrationClient(t)
	for _, dev := range devices {
		t.Run(dev, func(t *testing.T) {
			body, err := c.get(t.Context(), dev, "entities")
			require.NoError(t, err)
			assertRoundTrip[map[string]entity](t, body)
		})
	}
}

// assertKind checks that exactly the kind field matching e.Type is set.
func assertKind(t *testing.T, key string, e Entity) {
	t.Helper()
	set := map[EntityType]bool{
		EntityNumber:  e.Number != nil,
		EntityBoolean: e.Boolean != nil,
		EntityEnum:    e.Enum != nil,
		EntityString:  e.String != nil,
	}
	assert.Contains(t, []EntityType{EntityNumber, EntityBoolean, EntityEnum, EntityString, EntityCommand}, e.Type, "entity %s", key)
	for typ, isSet := range set {
		assert.Equal(t, typ == e.Type, isSet, "entity %s: %s field set = %v", key, typ, isSet)
	}
	if e.Enum != nil && e.Enum.Index != nil {
		assert.NotEmpty(t, e.Enum.Label(), "entity %s: index out of range", key)
	}
}

func TestEntity(t *testing.T) {
	c := newIntegrationClient(t)

	get := func(t *testing.T, device, name string) *Entity {
		t.Helper()
		e, err := c.Entity(t.Context(), device, name)
		require.NoError(t, err)
		assertKind(t, name, *e)
		return e
	}

	t.Run("number", func(t *testing.T) {
		e := get(t, DeviceBoiler, "curflowtemp")
		assert.Equal(t, "curflowtemp", e.Name)
		assert.Empty(t, e.Circuit)
		require.NotNil(t, e.Number.Value)
		assert.Equal(t, "°C", e.Number.Unit)
		assert.Nil(t, e.Number.Range, "read-only")
		_, ok := e.Number.Duration()
		assert.False(t, ok)
	})

	t.Run("writeable number on a circuit", func(t *testing.T) {
		e := get(t, DeviceBoiler, "dhw/seltemp")
		assert.Equal(t, "dhw", e.Circuit)
		assert.True(t, e.Writeable)
		require.NotNil(t, e.Number.Range)
		assert.Less(t, e.Number.Range.Min, e.Number.Range.Max)
	})

	t.Run("duration", func(t *testing.T) {
		e := get(t, DeviceBoiler, "burnworkmin")
		assert.Equal(t, "min", e.Number.Unit)
		d, ok := e.Number.Duration()
		require.True(t, ok)
		assert.Equal(t, time.Duration(*e.Number.Value)*time.Minute, d)
	})

	t.Run("boolean", func(t *testing.T) {
		e := get(t, DeviceBoiler, "heatingactivated")
		assert.NotNil(t, e.Boolean.Value)
	})

	t.Run("system boolean", func(t *testing.T) {
		e := get(t, DeviceSystem, "system/psram")
		assert.NotNil(t, e.Boolean.Value)
	})

	t.Run("enum", func(t *testing.T) {
		e := get(t, DeviceThermostat, "hc1/mode")
		assert.Equal(t, "hc1", e.Circuit)
		require.NotNil(t, e.Enum.Index)
		assert.Contains(t, e.Enum.Options, e.Enum.Label())
	})

	t.Run("write-only enum", func(t *testing.T) {
		e := get(t, DeviceBoiler, "reset")
		assert.False(t, e.Readable)
		assert.NotEmpty(t, e.Enum.Options)
		assert.Nil(t, e.Enum.Index)
		assert.Empty(t, e.Enum.Label())
	})

	t.Run("string", func(t *testing.T) {
		e := get(t, DeviceSystem, "system/version")
		assert.Equal(t, "system", e.Circuit)
		require.NotNil(t, e.String.Value)
		assert.NotEmpty(t, *e.String.Value)
	})

	t.Run("temperature sensor", func(t *testing.T) {
		e := get(t, DeviceTemperatureSensor, "gateway_temperature")
		require.NotNil(t, e.Sensor)
		assert.NotEmpty(t, e.Sensor.ID)
		assert.NotNil(t, e.Number.Value)
	})

	t.Run("analog sensor", func(t *testing.T) {
		e := get(t, DeviceAnalogSensor, "core_voltage")
		require.NotNil(t, e.Sensor)
		assert.NotNil(t, e.Sensor.GPIO)
		assert.Equal(t, "V", e.Number.Unit)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := c.Entity(t.Context(), DeviceBoiler, "nosuchentity")
		var apiErr *APIError
		require.ErrorAs(t, err, &apiErr)
		assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
	})
}

func TestEmptyArguments(t *testing.T) {
	c := newIntegrationClient(t)
	ctx := t.Context()

	_, err := c.Values(ctx, " ")
	assert.ErrorIs(t, err, ErrEmptyDevice)
	_, err = c.Info(ctx, "")
	assert.ErrorIs(t, err, ErrEmptyDevice)
	_, err = c.Commands(ctx, "")
	assert.ErrorIs(t, err, ErrEmptyDevice)
	_, err = c.Entities(ctx, "")
	assert.ErrorIs(t, err, ErrEmptyDevice)
	_, err = c.Entity(ctx, DeviceBoiler, "")
	assert.ErrorIs(t, err, ErrEmptyEntity)
	_, err = c.EntityAttribute(ctx, DeviceBoiler, "curflowtemp", "")
	assert.ErrorIs(t, err, ErrEmptyAttribute)
}

func TestEntityAttribute(t *testing.T) {
	c := newIntegrationClient(t)

	got, err := c.EntityAttribute(t.Context(), DeviceBoiler, "curflowtemp", "fullname")
	require.NoError(t, err)
	assert.Equal(t, "current flow temperature", got)

	got, err = c.EntityAttribute(t.Context(), DeviceThermostat, "hc1/seltemp", "value")
	require.NoError(t, err)
	assert.NotEmpty(t, got)
}
