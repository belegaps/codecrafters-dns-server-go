package dns

import (
	"bytes"
	"encoding/binary"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/codecrafters-io/dns-server-starter-go/require"
)

func TestReadQuestion(t *testing.T) {
	in := mockEncodeQuestion("example.com", A, IN)

	lc := NewLabelCache()
	q, err := ReadQuestion(lc, bytes.NewReader(in))
	require.NoError(t, err)

	require.Equal(t, "example", q.Labels[0])
	require.Equal(t, "com", q.Labels[1])
	require.Equal(t, A, q.Type)
	require.Equal(t, IN, q.Class)
}

func TestWriteQuestion(t *testing.T) {
	want := mockEncodeQuestion("example.com", A, IN)

	q := Question{FromDomain("example.com"), A, IN}

	var buf bytes.Buffer
	written, err := q.WriteTo(&buf)
	require.NoError(t, err)
	require.Equal(t, buf.Len(), int(written))

	if !slices.Equal(want, buf.Bytes()) {
		t.Errorf("expected %v; got %v", want, buf.Bytes())
	}
}

func mockEncodeQuestion(name string, qtype Type, qclass Class) []byte {
	if !strings.HasSuffix(name, ".") {
		name += "."
	}

	var buf bytes.Buffer
	for _, label := range strings.Split(name, ".") {
		lb := []byte(label)
		_ = binary.Write(&buf, binary.BigEndian, byte(len(lb)))
		buf.Write(lb)
	}

	_ = binary.Write(&buf, binary.BigEndian, qtype)
	_ = binary.Write(&buf, binary.BigEndian, qclass)
	return buf.Bytes()
}

func mockWriteQuestion(t *testing.T, q Question, out io.Writer) {
	t.Helper()

	domain := strings.Join(q.Labels, ".")
	_, err := out.Write(mockEncodeQuestion(domain, q.Type, q.Class))
	require.NoError(t, err)
}
