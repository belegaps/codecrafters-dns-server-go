package dns

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/codecrafters-io/dns-server-starter-go/require"
)

func TestReadQuestion(t *testing.T) {
	in := writeQuestion("example.com", A, IN)

	q, err := ReadQuestion(bytes.NewReader(in))
	require.NoError(t, err)

	require.Equal(t, "example", q.Labels[0])
	require.Equal(t, "com", q.Labels[1])
	require.Equal(t, A, q.Type)
	require.Equal(t, IN, q.Class)
}

func writeQuestion(name string, qtype Type, qclass Class) []byte {
	var buf bytes.Buffer
	for _, label := range strings.Split(name, ".") {
		lb := []byte(label)
		_ = binary.Write(&buf, binary.BigEndian, byte(len(lb)))
		buf.Write(lb)
	}
	_ = binary.Write(&buf, binary.BigEndian, byte(0))
	_ = binary.Write(&buf, binary.BigEndian, qtype)
	_ = binary.Write(&buf, binary.BigEndian, qclass)
	return buf.Bytes()
}
