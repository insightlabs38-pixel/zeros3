from pathlib import Path
import difflib
src=Path('/tmp/zs-base235/zeros3.go').read_text()
start=src.index('units := map[string]float64',src.index('func (z *BudgetSize) UnmarshalJSON'))
end=src.index('\n\treturn nil',start)
old=src[start:end]
new='''units := map[string]uint64{"": 1, "B": 1, "KB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12, "PB": 1e15,
		"KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30, "TiB": 1 << 40, "PiB": 1 << 50}
	u, ok := units[strings.TrimSpace(text[at:])]
	whole, frac, _ := strings.Cut(text[:at], ".")
	bad := func() error { return fmt.Errorf("%q is not a size such as \\"10GiB\\"", text) }
	if !ok || len(whole)+len(frac) == 0 {
		return bad()
	}
	// Convert the decimal fraction exactly, rounding down to a whole byte.
	// Right-to-left long multiplication keeps the carry below the unit;
	// even the largest supported unit times ten fits comfortably in uint64.
	var f uint64
	for i := len(frac); i > 0; i-- {
		d := frac[i-1]
		if d < '0' || d > '9' {
			return bad()
		}
		f = (uint64(d-'0')*u + f) / 10
	}
	limit := (uint64(math.MaxInt64) - f) / u
	var n uint64
	for i := range len(whole) {
		d := uint64(whole[i]-'0')
		if d > 9 || n > limit/10 || n == limit/10 && d > limit%10 {
			return bad()
		}
		n = n*10 + d
	}
	*z = BudgetSize(n*u + f)'''
# Python quoting above produces the exact Go diagnostic. Verify syntax with gofmt only on patch result if needed.
changed=src[:start]+new+src[end:]
Path('studies/2786/native.patch').write_text(''.join(difflib.unified_diff(src.splitlines(True),changed.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
