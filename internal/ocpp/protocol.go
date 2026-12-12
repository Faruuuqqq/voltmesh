// Package ocpp implements the JSON framing and supported schema subset.
package ocpp

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/coder/websocket"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"strings"
	"time"
)

type Map = map[string]any

const Protocol = "ocpp2.0.1"

//go:embed schemas/*.json
var files embed.FS
var schemas = map[string]*jsonschema.Schema{}

func init() {
	c := jsonschema.NewCompiler()
	c.AssertFormat = true
	names, _ := files.ReadDir("schemas")
	for _, n := range names {
		b, _ := files.ReadFile("schemas/" + n.Name())
		if err := c.AddResource(n.Name(), bytes.NewReader(b)); err != nil {
			panic(err)
		}
		s, err := c.Compile(n.Name())
		if err != nil {
			panic(err)
		}
		schemas[strings.TrimSuffix(n.Name(), ".json")] = s
	}
}
func Check(name string, p Map) error {
	s := schemas[name]
	if s == nil {
		return errors.New("unsupported action")
	}
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	var v any
	if e = json.Unmarshal(b, &v); e != nil {
		return e
	}
	return s.Validate(v)
}

type Frame struct {
	Type       int
	ID, Action string
	Payload    Map
}

func Decode(data []byte) (f Frame, err error) {
	var a []json.RawMessage
	if json.Unmarshal(data, &a) != nil || len(a) < 3 || json.Unmarshal(a[0], &f.Type) != nil || json.Unmarshal(a[1], &f.ID) != nil || len(f.ID) == 0 || len(f.ID) > 36 {
		return f, errors.New("FormatViolation")
	}
	switch f.Type {
	case 2:
		if len(a) != 4 || json.Unmarshal(a[2], &f.Action) != nil {
			return f, errors.New("FormatViolation")
		}
		if schemas[f.Action+"Request"] == nil {
			return f, errors.New("NotImplemented")
		}
	case 3:
		if len(a) != 3 {
			return f, errors.New("FormatViolation")
		}
	case 4:
		if len(a) != 5 || json.Unmarshal(a[2], &f.Action) != nil {
			return f, errors.New("FormatViolation")
		}
	default:
		return f, errors.New("MessageTypeNotSupported")
	}
	if json.Unmarshal(a[len(a)-1], &f.Payload) != nil || f.Payload == nil {
		return f, errors.New("FormatViolation")
	}
	if f.Type == 2 && Check(f.Action+"Request", f.Payload) != nil {
		return f, errors.New("PropertyConstraintViolation")
	}
	return
}
func Write(ctx context.Context, c *websocket.Conn, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if len(b) > 65536 {
		return fmt.Errorf("large frame")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return c.Write(ctx, websocket.MessageText, b)
}
func Error(id, code string) []any { return []any{4, id, code, "Request rejected", Map{}} }
func Now() string                 { return time.Now().UTC().Format(time.RFC3339Nano) }
func Num(m Map, k string) int     { n, _ := m[k].(float64); return int(n) }
func Str(m Map, k string) string  { s, _ := m[k].(string); return s }
func Obj(m Map, k string) Map     { x, _ := m[k].(Map); return x }
func First(m Map, k string) Map {
	a, _ := m[k].([]any)
	if len(a) > 0 {
		v, _ := a[0].(Map)
		return v
	}
	return nil
}
