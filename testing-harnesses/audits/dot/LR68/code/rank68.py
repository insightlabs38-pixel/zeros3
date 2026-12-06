from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]); s=a.read_text()
s=s.replace('"bytes"','"bytes"\n\t"encoding/binary"',1)
s=s.replace('order      []uint32','order      []uint32\n\tinverse []uint32\n\tword bool',1)
s=s.replace('case "fixed4", "radix4":','case "fixed4", "radix4", "rank4", "rankword4":')
s=s.replace('if q.stride == 0 {\n\t\tq.ends', '''if mode == "rank4" || mode == "rankword4" {
		q.inverse = make([]uint32, len(q.order))
		for rank, id := range q.order {
			q.inverse[id] = uint32(rank)
		}
		q.word = mode == "rankword4" && overN == 0
	}
	if q.stride == 0 {
		q.ends''',1)
s=s.replace('copy(q.data[i*q.stride:(i+1)*q.stride], b)', '''slot := i
			if q.inverse != nil {slot = int(q.inverse[i])}
			copy(q.data[slot*q.stride:(slot+1)*q.stride], b)''',1)
s=s.replace('cap(q.order)*4 + cap(q.wide)', 'cap(q.order)*4 + cap(q.inverse)*4 + cap(q.wide)',1)
s=s.replace('j := int(i) * q.stride', '''slot:=i
		if q.inverse != nil {slot = q.inverse[i]}
		j := int(slot) * q.stride''',1)
pos=s.index('func (q *compact68) Put(')
s=s[:pos]+'''func (q *compact68) rankKey(r int) []byte {
	i:=q.order[r]
	if q.inverse != nil && int(q.widths[i]) <= q.stride {
		j:=r*q.stride
		return q.data[j:j+q.stride]
	}
	return q.key(i)
}

''' + s[pos:]
s=s.replace('''j := lo + sort.Search(hi-lo, func(k int) bool {
			return bytes.Compare(q.key(q.order[lo+k]), needle) >= 0
		})''','''var j int
		if q.word {
			var buf [4]byte
			copy(buf[:], needle)
			v:=binary.BigEndian.Uint32(buf[:])
			j=lo+sort.Search(hi-lo,func(k int)bool {
				return binary.BigEndian.Uint32(q.data[4*(lo+k):])>=v
			})
		} else {
			j = lo + sort.Search(hi-lo, func(k int) bool {
				return bytes.Compare(q.rankKey(lo+k), needle) >= 0
			})
		}''')
s=s.replace('q.key(q.order[lo+j])[:n]','q.rankKey(lo+j)[:n]').replace('q.key(q.order[l+j])[:n]','q.rankKey(l+j)[:n]')
b.write_text(s)
