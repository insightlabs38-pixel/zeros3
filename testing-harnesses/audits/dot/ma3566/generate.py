from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]); s=a.read_text()
i=s.index('func (s *Store) ListMultipartUploads(')
j=s.index('// multipartETag',i)
p='slices.SortFunc(out,'
v=s[i:j]
assert v.count(p)==1
old='cp := prefix + remainder[:idx+len(delimiter)]'
new='cp := up.key[:len(prefix)+idx+len(delimiter)]'
assert v.count(old)==1
v=v.replace(old,new).replace(p,'''if ma3566CompactEnabled.Load() && delimiter != "" && len(out) >= 2048 {
        out = ma3566GroupRepresentatives(out, len(prefix), delimiter)
    }
    slices.SortFunc(out,''',1)
extra='''var ma3566CompactEnabled atomic.Bool

func ma3566GroupRepresentatives(rows []*multipartUpload, start int, delim string) []*multipartUpload {
	const budget, sample = 1024, 64
	group := func(up *multipartUpload) string {
		i := strings.Index(up.key[start:], delim)
		if i < 0 { return "" }
		return up.key[:start+i+len(delim)]
	}
	var groups [sample]string
	var count, repeated int
	for _, up := range rows[:sample] {
		cp := group(up)
		if cp == "" { continue }
		if slices.Contains(groups[:count],cp) { repeated++; continue }
		groups[count] = cp
		count++
	}
	if repeated < 16 {return rows}
	last := make(map[string]*multipartUpload, count)
	flat := make([]*multipartUpload, 0, 64)
	for _, up := range rows {
		cp := group(up)
		if cp == "" {
			if len(last)+len(flat)==budget {return rows}
			flat=append(flat,up)
			continue
		}
		old, exists := last[cp]
		if !exists && len(last)+len(flat)==budget {return rows}
		if !exists || up.key>old.key || (up.key==old.key && up.uploadID>old.uploadID) { last[cp]=up }
	}
	n:=copy(rows,flat)
	for _,up:=range last {rows[n]=up;n++}
	clear(rows[n:])
	return rows[:n:n]
}

'''
b.write_text(s[:i]+v+extra+s[j:])
