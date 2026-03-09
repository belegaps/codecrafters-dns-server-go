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
	Labels LabelSequence
	Type   Type
	Class  Class
}

func ReadQuestion(lc *LabelCache, r io.ReadSeeker) (q Question, err error) {
	q.Labels, err = ReadLabelSequence(lc, r)
	if err != nil {
		return
	}

	err = binary.Read(r, binary.BigEndian, &q.Type)
	if err == nil {
		err = binary.Read(r, binary.BigEndian, &q.Class)
	}
	return
}

func (q *Question) WriteTo(w io.Writer) (num int64, err error) {
	num, err = q.Labels.WriteTo(w)
	if err == nil {
		err = binary.Write(w, binary.BigEndian, q.Type)
	}
	if err == nil {
		err = binary.Write(w, binary.BigEndian, q.Class)
	}
	num += 4
	return
}
