package dns

import (
	"strings"
	"testing"

	"github.com/codecrafters-io/dns-server-starter-go/require"
)

func TestStringer(t *testing.T) {
	tests := []struct {
		name   string
		runner func(t *testing.T)
	}{
		{"type", testStringerType},
		{"id", testStringerId},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.runner(t)
		})
	}
}

func testStringerType(t *testing.T) {
	tests := []struct {
		name     string
		response bool
		prefix   string
	}{
		{"query", false, "Query"},
		{"response", true, "Response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Header{
				Flags: HeaderFlags{
					QueryResponse: tt.response,
				},
			}

			got := h.String()
			if !strings.HasPrefix(got, tt.prefix) {
				t.Errorf("String() expected prefix %q, got %q", tt.prefix, got)
			}
		})
	}
}

func testStringerId(t *testing.T) {
	h := Header{
		Id: 1234,
	}
	got := h.String()
	if !strings.Contains(got, "#1234") {
		t.Errorf("String() did not contain #1234")
	}
}

func TestHeaderFlags(t *testing.T) {
	hf := DecodeHeaderFlags(0b1010110110001010)
	require.True(t, hf.QueryResponse)
	require.Equal(t, uint16(5), hf.OperationCode)
	require.True(t, hf.AuthoritativeAnswer)
	require.False(t, hf.Truncation)
	require.True(t, hf.RecursionDesired)
	require.True(t, hf.RecursionAvailable)
	require.Equal(t, uint16(10), hf.ResponseCode)
}
