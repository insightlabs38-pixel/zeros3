from pathlib import Path
s=Path('tmp/control/zeros3.go').read_text()

i=s.index('func (f *repSTFile) parseHeader(')
j=s.index('// Port source: zeros3-z3/st/st.go\nfunc (f *repSTFile) parseMetadata',i)
st=s[i:j]
st=st.replace('''	for i := len(hdr) - 1; i >= 0 && repSTisJSONSpace(hdr[i]); i-- {
		f.PadLen++
	}
''','')
st=st.replace('seen := map[string]bool{}','sawMetadata := false')
st=st.replace('''		if seen[key] {
			return fmt.Errorf("%w: duplicate key %q", repSTErrMalformed, key)
		}
		seen[key] = true
		if key == "__metadata__" {
''','''		if key == "__metadata__" {
			if sawMetadata {
				return fmt.Errorf("%w: duplicate key %q", repSTErrMalformed, key)
			}
			sawMetadata = true
''')
st=st.replace('''		if len(tensors) >= opt.MaxTensors {''','''		if _, seen := f.byName[key]; seen {
			return fmt.Errorf("%w: duplicate key %q", repSTErrMalformed, key)
		}
		if len(tensors) >= opt.MaxTensors {''')
st=st.replace('''		tensors = append(tensors, t)''','''		f.byName[key] = len(tensors)
		tensors = append(tensors, t)''')
st=st.replace('''	return f.validate(tensors, opt)''','''	f.PadLen = len(hdr) - int(dec.InputOffset())
	return f.validate(tensors, opt)''')
# Input already requires unique names. The comparator therefore totally orders
# equal offsets; a stable sort is not needed.
x=s[:i]+st+s[j:]
i=x.index('func (f *repSTFile) validate(')
j=x.index('\tvar next int64',i)
a=x.index('\tsort.SliceStable(',i)
x=x[:a]+'''	slices.SortFunc(ts, func(a, b repSTTensor) int {
		if v := cmp.Compare(a.Begin, b.Begin); v != 0 {
			return v
		}
		if v := cmp.Compare(a.End, b.End); v != 0 {
			return v
		}
		return cmp.Compare(a.Name, b.Name)
	})
'''+x[j:]

i=x.index('func (b *repGGreader) skipString(')
j=x.index('func repGGParse(',i)
gg=x[i:j].replace('skipString(lim repGGLimits, keep int)', 'skipString(lim repGGLimits, keep int, retain bool)')
gg=gg.replace('''		return string(s), err''','''		if retain {
			return string(s), err
		}
		return "", err''',1)
gg=gg.replace('b.skipString(lim, 256)','b.skipString(lim, 256, depth == 0)')
alias=x[:i]+gg+x[j:]
pool=alias.replace('''		nb := make([]byte, want)
		got, err := b.r.ReadAt(nb, b.pos)''','''		// Returned byte slices are consumed before the next call to need.
		nb := b.buf
		if int64(cap(nb)) < want {
			nb = make([]byte, want)
		} else {
			nb = nb[:want]
		}
		got, err := b.r.ReadAt(nb, b.pos)''',1)
ramp=pool.replace('''		want := max(n, 1<<20)''','''		// Favor a small first window; grow as a real metadata walk crosses it.
		target := max(64<<10, min(1<<20, 4*cap(b.buf)))
		want := max(n, int64(target))''',1)
for name,v in [('st',x),('parser',alias),('pool',pool),('ramp',ramp)]:
	p=Path('tmp')/name/'zeros3.go';p.parent.mkdir(parents=True,exist_ok=True);p.write_text(v)
