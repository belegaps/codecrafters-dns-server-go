package dns

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	queryResponse       uint16 = 0b000000000000001
	operationCode              = 0b000000000011110
	authoritativeAnswer        = 0b0000000000100000
	truncation                 = 0b0000000001000000
	recursionDesired           = 0b0000000010000000
	recursionAvailable         = 0b0000000100000000
	responseCode               = 0b1111000000000000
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

type Header struct {
	Id                    uint16
	Flags                 HeaderFlags
	QuestionCount         uint16
	AnswerRecordCount     uint16
	AuthorityRecordCount  uint16
	AdditionalRecordCount uint16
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

func DecodeHeader(buf []byte) (m Header, err error) {
	b := bytes.NewBuffer(buf)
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

func DecodeHeaderFlags(flags uint16) (mf HeaderFlags) {
	mf.QueryResponse = (flags & queryResponse) != 0
	mf.OperationCode = (flags & operationCode) >> 1
	mf.AuthoritativeAnswer = (flags & authoritativeAnswer) != 0
	mf.Truncation = (flags & truncation) != 0
	mf.RecursionDesired = (flags & recursionDesired) != 0
	mf.RecursionAvailable = (flags & recursionAvailable) != 0
	mf.ResponseCode = (flags & responseCode) >> 12
	return
}

func (h Header) Encode() ([]byte, error) {
	var buffer bytes.Buffer
	err := binary.Write(&buffer, binary.BigEndian, h.Id)
	if err == nil {
		err = binary.Write(&buffer, binary.BigEndian, h.flags())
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

func (h Header) flags() uint16 {
	flags := uint16(0)
	if h.Flags.QueryResponse {
		flags |= queryResponse
	}
	flags |= (h.Flags.OperationCode << 1) & operationCode
	if h.Flags.AuthoritativeAnswer {
		flags |= authoritativeAnswer
	}
	if h.Flags.Truncation {
		flags |= truncation
	}
	if h.Flags.RecursionDesired {
		flags |= recursionDesired
	}
	if h.Flags.RecursionAvailable {
		flags |= recursionAvailable
	}
	flags |= (h.Flags.ResponseCode << 12) & responseCode
	return flags
}

var _ fmt.Stringer = Header{}
