package dns

type Label struct {
	label string
	next  uint16
}
type LabelCache struct {
	cache map[uint16]Label
}

func NewLabelCache() *LabelCache {
	return &LabelCache{make(map[uint16]Label)}
}

func (lc *LabelCache) Fetch(offset uint16) (ls LabelSequence) {
	for {
		ce := lc.cache[offset]
		ls = append(ls, ce.label)
		if ce.label == "" {
			return
		}
		offset = ce.next
	}
}

func (lc *LabelCache) Add(offset uint16, label string, next uint16) {
	lc.cache[offset] = Label{label: label, next: next}
}
