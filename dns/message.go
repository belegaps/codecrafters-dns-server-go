package dns

import (
	"bytes"
	"io"
)

type Message struct {
	Header
	Questions []Question
	Answers   []ResourceRecord
}

func ReadMessage(buf io.ReadSeeker) (m *Message, err error) {
	m = &Message{}

	m.Header, err = ReadHeader(buf)
	if err != nil {
		return nil, err
	}

	lc := NewLabelCache()
	for i := 0; i < int(m.Header.QuestionCount); i++ {
		q, err := ReadQuestion(lc, buf)
		if err != nil {
			return nil, err
		}

		m.Questions = append(m.Questions, q)
	}

	for i := 0; i < int(m.Header.AnswerRecordCount); i++ {
		rr, err := ReadResourceSection(lc, buf)
		if err != nil {
			return nil, err
		}

		m.Answers = append(m.Answers, *rr)
	}

	return m, err
}

func (m *Message) WriteTo(out io.Writer) (num int64, err error) {
	h := m.Header
	h.QuestionCount = uint16(len(m.Questions))
	h.AnswerRecordCount = uint16(len(m.Answers))

	written, err := h.WriteTo(out)
	if err != nil {
		return
	}
	num += written

	for _, q := range m.Questions {
		written, err = q.WriteTo(out)
		if err != nil {
			return
		}
		num += written
	}

	for _, a := range m.Answers {
		written, err = a.WriteTo(out)
		if err != nil {
			return
		}
		num += written
	}

	return
}

func (m *Message) Encode() ([]byte, error) {
	var buf bytes.Buffer

	_, err := m.WriteTo(&buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
