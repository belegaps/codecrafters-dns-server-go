package dns

import (
	"encoding/binary"
	"io"
	"strings"
)

type LabelSequence []string

func FromDomain(domain string) LabelSequence {
	if !strings.HasSuffix(domain, ".") {
		domain += "."
	}
	return strings.Split(domain, ".")
}

func ReadLabelSequence(r io.Reader) (ls LabelSequence, err error) {
	var l byte
	err = binary.Read(r, binary.BigEndian, &l)
	if err != nil {
		return nil, err
	}

	for l > 0 {
		label := make([]byte, l)
		_, err = r.Read(label)
		if err != nil {
			return nil, err
		}

		ls = append(ls, string(label))

		err = binary.Read(r, binary.BigEndian, &l)
		if err != nil {
			return nil, err
		}
	}

	return append(ls, ""), nil
}

func (ls LabelSequence) WriteTo(w io.Writer) (num int64, err error) {
	var written int
	for _, label := range ls {
		encoded := []byte(label)

		written, err = w.Write([]byte{byte(len(encoded))})
		num += int64(written)

		if err == nil {
			written, err = w.Write(encoded)
			num += int64(written)
		}

		if err != nil {
			return
		}
	}
	return
}
