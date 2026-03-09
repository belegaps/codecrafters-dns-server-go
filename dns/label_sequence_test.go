package dns

import (
	"bytes"
	"slices"
	"testing"

	"github.com/codecrafters-io/dns-server-starter-go/require"
)

func TestFromDomain(t *testing.T) {
	ls := FromDomain("example.org")
	require.Equal(t, 3, len(ls))
	require.Equal(t, "", ls[2])
}

func TestWriteTo(t *testing.T) {
	want := []byte{7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'o', 'r', 'g', 0}
	ls := FromDomain("example.org")

	var buf bytes.Buffer
	n, err := ls.WriteTo(&buf)
	require.NoError(t, err)
	require.Equal(t, len(want), int(n))

	got := buf.Bytes()
	if !slices.Equal(want, got) {
		t.Errorf("expected %v; got %v", want, got)
	}
}

func TestReadLabelSequence(t *testing.T) {
	lc := NewLabelCache()
	want := LabelSequence{"example", "com", ""}

	b := []byte{7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0}
	got, err := ReadLabelSequence(lc, bytes.NewReader(b))
	require.NoError(t, err)

	if !slices.Equal(want, got) {
		t.Errorf("expected %v; got %v", want, got)
	}
}

func TestReadCompressedLabelSequence(t *testing.T) {
	lc := NewLabelCache()
	want := LabelSequence{"cv", "example", "com", ""}

	b := []byte{7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0, 2, 'c', 'v', 192, 0}
	r := bytes.NewReader(b)

	_, err := ReadLabelSequence(lc, r)
	require.NoError(t, err)

	got, err := ReadLabelSequence(lc, r)
	require.NoError(t, err)

	if !slices.Equal(want, got) {
		t.Errorf("expected %v; got %v", want, got)
	}
}
