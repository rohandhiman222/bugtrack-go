package bugtrack

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"time"
)

type Config struct {
	APIKey   string
	Endpoint string
	Timeout  time.Duration
}

type StackFrame struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Function string `json:"function"`
}

type Event struct {
	APIKey     string       `json:"apiKey"`
	Message    string       `json:"message"`
	ErrorClass string       `json:"errorClass"`
	Stacktrace []StackFrame `json:"stacktrace"`
	OccurredAt time.Time    `json:"occurredAt"`
}

type Client struct {
	config     Config
	httpClient *http.Client
}

func New(config Config) *Client {
	if config.Endpoint == "" {
		config.Endpoint = "http://localhost:8081/events"
	}

	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}

	client := &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}

	return client
}

func (c *Client) Notify(err error) error {
	if err == nil {
		return nil
	}

	event := c.buildEvent(err)

	return c.send(event)
}

func (c *Client) buildEvent(err error) *Event {
	event := &Event{
		APIKey:     c.config.APIKey,
		Message:    err.Error(),
		ErrorClass: fmt.Sprintf("%T", err),
		Stacktrace: captureStack(4),
		OccurredAt: time.Now().UTC(),
	}

	return event
}

func captureStack(skip int) []StackFrame {
	const depth = 32

	pcs := make([]uintptr, depth)

	n := runtime.Callers(skip, pcs)

	frames := runtime.CallersFrames(pcs[:n])

	var stack []StackFrame

	for {
		frame, more := frames.Next()

		stack = append(stack, StackFrame{
			File:     frame.File,
			Line:     frame.Line,
			Function: frame.Function,
		})

		if !more {
			break
		}
	}

	return stack
}

func (c *Client) send(event *Event) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		c.config.Endpoint,
		bytes.NewBuffer(body),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.config.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	return nil
}
