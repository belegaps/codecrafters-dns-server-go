package dns

import (
	"encoding/binary"
	"io"
)

type ResourceRecord struct {
	Name       LabelSequence
	Type       Type
	Class      Class
	TimeToLive uint32
	RData      []byte
}

func (rr *ResourceRecord) WriteTo(w io.Writer) (num int64, err error) {
	var written int
	num, err = rr.Name.WriteTo(w)
	if err != nil {
		return
	}

	err = binary.Write(w, binary.BigEndian, rr.Type)
	if err == nil {
		err = binary.Write(w, binary.BigEndian, rr.Class)
	}
	if err == nil {
		err = binary.Write(w, binary.BigEndian, rr.TimeToLive)
	}
	if err == nil {
		err = binary.Write(w, binary.BigEndian, uint16(len(rr.RData)))
	}
	if err == nil {
		written, err = w.Write(rr.RData)
		num += int64(written + 10)
	}
	return
}
