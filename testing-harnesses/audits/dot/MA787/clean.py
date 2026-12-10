from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:]);s=src.read_text()
s=s.replace('ma784DecodeMode','hcLz4z3DecodeMode')
s=s.replace('want, lim, nil, true)', 'want, lim, true)',1)
s=s.replace('lim hcLz4z3Limits, scratch []byte, keep bool)', 'lim hcLz4z3Limits, keep bool)',1)
old='''	var out []byte
	if cap(scratch) >= nh+max(want, 0) && scratch != nil {
		out = scratch[:nh]
	} else {
		out = make([]byte, nh, nh+max(want, 0))
	}'''
assert s.count(old)==1
s=s.replace(old,'	out := make([]byte, nh, nh+max(want, 0))',1)
old='''	var plain []byte
	var err error
	if ma787PayloadOnly {
		plain, _, err = hcLz4z3DecodeMode(payload[k:], nil, int(n), repSSlz4Limits(lim), nil, false)
	} else {
		plain, _, err = hcLz4z3Decode(payload[k:], int(n), repSSlz4Limits(lim))
	}'''
assert s.count(old)==1
s=s.replace(old,'	plain, _, err := hcLz4z3DecodeMode(payload[k:], nil, int(n), repSSlz4Limits(lim), false)')
s=s.replace('var ma787PayloadOnly bool\n\n','')
dst.write_text(s)
