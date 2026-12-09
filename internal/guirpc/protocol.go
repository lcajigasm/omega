// Package guirpc is the newline-delimited JSON protocol between a native
// desktop frontend and omega's guiapp backend. One JSON object per line on
// stdin/stdout. Requests carry an id; push events (session messages) use
// kind "event" and no id.
package guirpc

import (
	"encoding/json"
)

// Envelope is one line on the wire.
type Envelope struct {
	Kind   string          `json:"kind"`             // "req", "res", "event"
	ID     int             `json:"id,omitempty"`     // request / response
	Method string          `json:"method,omitempty"` // for req
	Params json.RawMessage `json:"params,omitempty"` // for req: JSON array of args
	Result json.RawMessage `json:"result,omitempty"` // for res
	Error  string          `json:"error,omitempty"`  // for res
	Name   string          `json:"name,omitempty"`   // for event (e.g. "omega")
	Data   json.RawMessage `json:"data,omitempty"`   // for event
}

// EncodeReq builds a request line.
func EncodeReq(id int, method string, params any) ([]byte, error) {
	var raw json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		raw = b
	} else {
		raw = json.RawMessage("[]")
	}
	return json.Marshal(Envelope{Kind: "req", ID: id, Method: method, Params: raw})
}

// EncodeRes builds a success or error response.
func EncodeRes(id int, result any, errMsg string) ([]byte, error) {
	env := Envelope{Kind: "res", ID: id, Error: errMsg}
	if errMsg == "" && result != nil {
		b, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		env.Result = b
	} else if errMsg == "" {
		env.Result = json.RawMessage("null")
	}
	return json.Marshal(env)
}

// EncodeEvent builds a push event (session message).
func EncodeEvent(name string, data any) ([]byte, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Kind: "event", Name: name, Data: b})
}
