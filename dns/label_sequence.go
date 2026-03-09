package dns

import (
	"encoding/binary"
	"fmt"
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

func ReadLabelSequence(lc *LabelCache, r io.ReadSeeker) (ls LabelSequence, err error) {
	_, ls, err = readLabels(lc, r)
	return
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

func readLabels(
	lc *LabelCache,
	r io.ReadSeeker,
) (offset uint16, ls LabelSequence, err error) {
	offset, err = currentOffset(r)
	if err != nil {
		return
	}

	var high byte
	err = binary.Read(r, binary.BigEndian, &high)
	if err != nil {
		return
	}

	if isOffset(high) {
		var low byte
		err = binary.Read(r, binary.BigEndian, &low)
		if err != nil {
			return
		}

		offset = (uint16(high)<<8 | uint16(low)) & 0x3fff
		fmt.Printf("Using cached sequence: offset=%d\n", offset)
		return offset, lc.Fetch(offset), nil
	}

	buf := make([]byte, high)
	_, err = r.Read(buf)

	label := string(buf)
	if label == "" {
		lc.Add(offset, label, 0)
		return offset, LabelSequence{""}, nil
	}

	next, tail, err := readLabels(lc, r)
	if err != nil {
		return
	}

	lc.Add(offset, label, next)
	return offset, append(LabelSequence{label}, tail...), nil
}

func currentOffset(r io.Seeker) (offset uint16, err error) {
	off, err := r.Seek(0, io.SeekCurrent)
	if err != nil {
		return
	}

	offset = uint16(off)
	return
}

func isOffset(b byte) bool {
	return b&0b11000000 == 0b11000000
}
