package dns

import (
	"encoding/binary"
	"io"
	"strings"
	"testing"

	"github.com/codecrafters-io/dns-server-starter-go/require"
)

func TestHeaderFlagsEncode(t *testing.T) {
	tests := []struct {
		name  string
		flags HeaderFlags
		want  uint16
	}{
		{"query response", HeaderFlags{QueryResponse: true}, 0b1000_0000_0000_0000},
		{"operationcode", HeaderFlags{OperationCode: 13}, 0b0110_1000_0000_0000},
		{"authoritative answer", HeaderFlags{AuthoritativeAnswer: true}, 0b0000_0100_0000_0000},
		{"truncation", HeaderFlags{Truncation: true}, 0b0000_0010_0000_0000},
		{"recursion desired", HeaderFlags{RecursionDesired: true}, 0b0000_0001_0000_0000},
		{"recursion available", HeaderFlags{RecursionAvailable: true}, 0b0000_0000_1000_0000},
		{"response code", HeaderFlags{ResponseCode: 11}, 0b0000_0000_0000_1011},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.flags.Encode()
			if got != tt.want {
				t.Errorf("expected encoded value 0b%016b; got 0b%016b", tt.want, got)
			}
		})
	}
}

func TestHeaderFlagsDecode(t *testing.T) {
	tests := []struct {
		name  string
		want  HeaderFlags
		flags uint16
	}{
		{"query response", HeaderFlags{QueryResponse: true}, 0b1000_0000_0000_0000},
		{"operationcode", HeaderFlags{OperationCode: 13}, 0b0110_1000_0000_0000},
		{"authoritative answer", HeaderFlags{AuthoritativeAnswer: true}, 0b0000_0100_0000_0000},
		{"truncation", HeaderFlags{Truncation: true}, 0b0000_0010_0000_0000},
		{"recursion desired", HeaderFlags{RecursionDesired: true}, 0b0000_0001_0000_0000},
		{"recursion available", HeaderFlags{RecursionAvailable: true}, 0b0000_0000_1000_0000},
		{"response code", HeaderFlags{ResponseCode: 11}, 0b0000_0000_0000_1011},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeHeaderFlags(tt.flags)
			if got != tt.want {
				t.Errorf("expected flags %v; got %v", tt.want, got)
			}
		})
	}
}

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

func mockWriteHeader(t *testing.T, h Header, out io.Writer) {
	t.Helper()

	header := []uint16{
		h.Id,
		h.Flags.Encode(),
		h.QuestionCount,
		h.AnswerRecordCount,
		h.AuthorityRecordCount,
		h.AdditionalRecordCount,
	}

	for _, v := range header {
		require.NoError(t, binary.Write(out, binary.BigEndian, v))
	}
}
