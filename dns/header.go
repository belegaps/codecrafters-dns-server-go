package dns

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

const (
	queryResponse       uint16 = 0b1000000000000000
	operationCode              = 0b0111100000000000
	authoritativeAnswer        = 0b0000010000000000
	truncation                 = 0b0000001000000000
	recursionDesired           = 0b0000000100000000
	recursionAvailable         = 0b0000000010000000
	responseCode               = 0b0000000000001111
)

type HeaderFlags struct {
	QueryResponse       bool
	OperationCode       uint16
	AuthoritativeAnswer bool
	Truncation          bool
	RecursionDesired    bool
	RecursionAvailable  bool
	ResponseCode        uint16
}

func (h HeaderFlags) Encode() uint16 {
	flags := uint16(0)
	if h.QueryResponse {
		flags |= queryResponse
	}
	flags |= (h.OperationCode << 11) & operationCode
	if h.AuthoritativeAnswer {
		flags |= authoritativeAnswer
	}
	if h.Truncation {
		flags |= truncation
	}
	if h.RecursionDesired {
		flags |= recursionDesired
	}
	if h.RecursionAvailable {
		flags |= recursionAvailable
	}
	flags |= h.ResponseCode & responseCode
	return flags
}

type Header struct {
	Id                    uint16
	Flags                 HeaderFlags
	QuestionCount         uint16
	AnswerRecordCount     uint16
	AuthorityRecordCount  uint16
	AdditionalRecordCount uint16
}

func ReadHeader(b io.Reader) (m Header, err error) {
	var flags uint16
	fields := []*uint16{
		&m.Id,
		&flags,
		&m.QuestionCount,
		&m.AnswerRecordCount,
		&m.AuthorityRecordCount,
		&m.AdditionalRecordCount,
	}

	for _, field := range fields {
		err = binary.Read(b, binary.BigEndian, field)
		if err != nil {
			return
		}
	}

	m.Flags = DecodeHeaderFlags(flags)
	return m, nil
}

func (h Header) Encode() ([]byte, error) {
	var buffer bytes.Buffer
	err := binary.Write(&buffer, binary.BigEndian, h.Id)
	if err == nil {
		err = binary.Write(&buffer, binary.BigEndian, h.Flags.Encode())
	}
	if err == nil {
		err = binary.Write(&buffer, binary.BigEndian, h.QuestionCount)
	}
	if err == nil {
		err = binary.Write(&buffer, binary.BigEndian, h.AnswerRecordCount)
	}
	if err == nil {
		err = binary.Write(&buffer, binary.BigEndian, h.AuthorityRecordCount)
	}
	if err == nil {
		err = binary.Write(&buffer, binary.BigEndian, h.AdditionalRecordCount)
	}
	return buffer.Bytes(), err
}

func (h Header) WriteTo(w io.Writer) (num int64, err error) {
	b, err := h.Encode()
	if err != nil {
		return 0, err
	}

	n, err := w.Write(b)
	return int64(n), err
}

func (h Header) String() string {
	messageType := "Query"
	if h.Flags.QueryResponse {
		messageType = "Response"
	}

	var flags []string
	if h.Flags.AuthoritativeAnswer {
		flags = append(flags, "AA")
	}
	if h.Flags.Truncation {
		flags = append(flags, "TC")
	}
	if h.Flags.RecursionDesired {
		flags = append(flags, "RD")
	}
	if h.Flags.RecursionAvailable {
		flags = append(flags, "RA")
	}

	return fmt.Sprintf(
		"%s #%d Flags(%s) OpCode(%d) RCode(%d)",
		messageType,
		h.Id,
		strings.Join(flags, ", "),
		h.Flags.OperationCode,
		h.Flags.ResponseCode,
	)
}

var _ fmt.Stringer = Header{}

func DecodeHeaderFlags(flags uint16) (mf HeaderFlags) {
	mf.QueryResponse = (flags & queryResponse) != 0
	mf.OperationCode = (flags & operationCode) >> 11
	mf.AuthoritativeAnswer = (flags & authoritativeAnswer) != 0
	mf.Truncation = (flags & truncation) != 0
	mf.RecursionDesired = (flags & recursionDesired) != 0
	mf.RecursionAvailable = (flags & recursionAvailable) != 0
	mf.ResponseCode = flags & responseCode
	return
}
