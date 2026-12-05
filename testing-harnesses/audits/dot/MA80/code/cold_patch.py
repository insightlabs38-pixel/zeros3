#!/usr/bin/env python3
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='''		dict, err := io.ReadAll(flate.NewReader(bytes.NewReader(raw)))
		if err != nil {
			hcBrotliDictErr = err
			return
		}
'''
new='''		r := flate.NewReader(bytes.NewReader(raw))
		defer r.Close()
		dict := make([]byte, 122784)
		if _, err := io.ReadFull(r, dict); err != nil {
			hcBrotliDictErr = err
			return
		}
		var tail [1]byte
		if n, err := io.ReadFull(r, tail[:]); n != 0 || err != io.EOF {
			hcBrotliDictErr = hcBrotliz3ErrDictionary
			return
		}
'''
assert s.count(old)==1
Path(sys.argv[2]).write_text(s.replace(old,new))
