package dns

import (
	"bytes"
	"slices"
	"testing"

	"github.com/codecrafters-io/dns-server-starter-go/require"
)

func TestResourceRecordWriteTo(t *testing.T) {
	want := []byte{
		7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0,
		0, 1,
		0, 1,
		0, 0, 0x0e, 0x10,
		0, 10,
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9,
	}

	rr := &ResourceRecord{
		Name:       FromDomain("example.com"),
		Type:       A,
		Class:      IN,
		TimeToLive: 3600,
		RData:      []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	}

	var buf bytes.Buffer
	n, err := rr.WriteTo(&buf)
	require.NoError(t, err)
	require.Equal(t, len(want), int(n))

	if !slices.Equal(want, buf.Bytes()) {
		t.Errorf("expected %v; got %v", want, buf.Bytes())
	}
}
