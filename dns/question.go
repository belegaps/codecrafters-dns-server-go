package dns

import (
	"encoding/binary"
	"io"
)

type Type uint16

const (
	A Type = iota + 1
	NS
	MD
	MF
	CNAME
	SOA
	MB
	MG
	MR
	NULL
	WKS
	PTR
	HINFO
	MINFO
	MX
	TXT
)

var _ = []Type{A, NS, MD, MF, CNAME, SOA, MB, MG, MR, NULL, WKS, PTR, HINFO, MINFO, MX, TXT}

type Class uint16

const (
	IN Class = iota + 1
	CS
	CH
	HS
)

var _ = []Class{IN, CS, CH, HS}

type Question struct {
	Labels []string
	Type   Type
	Class  Class
}

func ReadQuestion(r io.Reader) (q Question, err error) {
	var length byte
	err = binary.Read(r, binary.BigEndian, &length)
	if err != nil {
		return
	}

	for length > 0 {
		label := make([]byte, length)
		_, err = r.Read(label)
		if err != nil {
			return
		}

		q.Labels = append(q.Labels, string(label))

		err = binary.Read(r, binary.BigEndian, &length)
		if err != nil {
			return
		}
	}

	err = binary.Read(r, binary.BigEndian, &q.Type)
	if err == nil {
		err = binary.Read(r, binary.BigEndian, &q.Class)
	}
	return
}

func (q *Question) WriteTo(w io.Writer) (num int64, err error) {
	for _, label := range q.Labels {
		encodedLabel := []byte(label)
		length := len(encodedLabel)
		err = binary.Write(w, binary.BigEndian, byte(length))
		if err == nil {
			_, err = w.Write(encodedLabel)
		}
		if err != nil {
			return
		}
		num += int64(length + 1)
	}
	err = binary.Write(w, binary.BigEndian, byte(0))
	if err == nil {
		err = binary.Write(w, binary.BigEndian, q.Type)
	}
	if err == nil {
		err = binary.Write(w, binary.BigEndian, q.Class)
	}
	num += 5
	return
}
