package dns

import (
	"io"
)

type Message struct {
	Header
	Questions []Question
}

func ReadMessage(buf io.Reader) (m *Message, err error) {
	m = &Message{}

	m.Header, err = ReadHeader(buf)
	if err != nil {
		return nil, err
	}

	for i := 0; i < int(m.Header.QuestionCount); i++ {
		q, err := ReadQuestion(buf)
		if err != nil {
			return nil, err
		}

		m.Questions = append(m.Questions, q)
	}

	return m, err
}
