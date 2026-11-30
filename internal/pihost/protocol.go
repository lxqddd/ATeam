package pihost

import "encoding/json"

type Spec struct {
	Bin  string
	Args []string
	Dir  string
	// Env is merged over a minimal base environment; the parent process
	// environment is not inherited.
	Env map[string]string
}

type Command struct {
	ID                string `json:"id,omitempty"`
	Type              string `json:"type"`
	Message           string `json:"message,omitempty"`
	StreamingBehavior string `json:"streamingBehavior,omitempty"`
}

type Response struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Command string          `json:"command"`
	Success bool            `json:"success"`
	Error   string          `json:"error"`
	Data    json.RawMessage `json:"data"`
}

type envelope struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type wireEvent = json.RawMessage
