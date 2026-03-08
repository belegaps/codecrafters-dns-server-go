package dns

import (
	"bytes"
	"io"
	"reflect"
	"testing"

	"github.com/codecrafters-io/dns-server-starter-go/require"
)

func TestFailingRead(t *testing.T) {
	var emptyBuffer bytes.Buffer

	_, err := ReadMessage(&emptyBuffer)
	require.Error(t, err)
}

func TestEmptyMessage(t *testing.T) {
	var expectedId uint16 = 5432
	var expectedFlags = HeaderFlags{
		QueryResponse:       true,
		OperationCode:       12,
		AuthoritativeAnswer: true,
		Truncation:          false,
		RecursionDesired:    true,
		RecursionAvailable:  false,
		ResponseCode:        5,
	}

	var buf bytes.Buffer
	mockWriteMessage(t, expectedId, expectedFlags, []Question{}, &buf)

	m, err := ReadMessage(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)

	require.Equal(t, expectedId, m.Id)
	require.Equal(t, expectedFlags, m.Flags)
	require.Equal(t, uint16(0), m.QuestionCount)
	require.Equal(t, uint16(0), m.AnswerRecordCount)
	require.Equal(t, uint16(0), m.AuthorityRecordCount)
	require.Equal(t, uint16(0), m.AdditionalRecordCount)
}

func TestReadingQuestions(t *testing.T) {
	want := []Question{
		{
			Labels: LabelSequence{"example", "com", ""},
			Type:   A,
			Class:  IN,
		},
		{
			Labels: LabelSequence{"cv", "example", "com", ""},
			Type:   A,
			Class:  IN,
		},
	}

	var buf bytes.Buffer
	mockWriteMessage(t, 1234, HeaderFlags{}, want, &buf)

	m, err := ReadMessage(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)

	got := m.Questions

	if !reflect.DeepEqual(want, got) {
		t.Errorf("Expected %v, got %v", want, got)
	}
}

func mockWriteMessage(t *testing.T, id uint16, flags HeaderFlags, questions []Question, out io.Writer) {
	h := Header{
		Id:                    id,
		Flags:                 flags,
		QuestionCount:         uint16(len(questions)),
		AnswerRecordCount:     0,
		AuthorityRecordCount:  0,
		AdditionalRecordCount: 0,
	}
	mockWriteHeader(t, h, out)

	for _, q := range questions {
		mockWriteQuestion(t, q, out)
	}
}
