package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/netip"
)

const MaxIPv6Headers = 32

var ErrTooManyHeaders = errors.New("use at most 32 headers")

type RequestHeaders []HeaderPair

func (h *RequestHeaders) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*h = nil
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(data))
	first, err := d.Token()
	if err != nil {
		return err
	}
	if first != json.Delim('[') {
		return errors.New("headers must be an array")
	}
	*h = nil
	for d.More() {
		if len(*h) == MaxIPv6Headers {
			return ErrTooManyHeaders
		}
		var pair HeaderPair
		if err := d.Decode(&pair); err != nil {
			return err
		}
		*h = append(*h, pair)
	}
	_, err = d.Token()
	return err
}

type HeaderPair struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type IPv6Request struct {
	URL            string         `json:"url"`
	Method         string         `json:"method"`
	Body           string         `json:"body"`
	Headers        RequestHeaders `json:"headers"`
	TimeoutSeconds *int           `json:"timeoutSeconds"`
	Token          string         `json:"token"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ProbeError struct {
	Category string `json:"category"`
	Message  string `json:"message"`
}

type IPv6Result struct {
	Outcome      string       `json:"outcome"`
	ElapsedMs    int64        `json:"elapsedMs"`
	PeerIP       string       `json:"peerIp,omitempty"`
	ResolvedIPs  []netip.Addr `json:"resolvedIps,omitempty"`
	AttemptedIPs []netip.Addr `json:"attemptedIps,omitempty"`
	Status       int          `json:"status,omitempty"`
	Headers      []HeaderPair `json:"headers"`
	Body         string       `json:"body"`
	Encoding     string       `json:"encoding,omitempty"`
	Truncated    bool         `json:"truncated"`
	Error        *ProbeError  `json:"error,omitempty"`
}
