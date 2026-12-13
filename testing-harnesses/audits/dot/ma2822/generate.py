#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
i=s.index('func verifyPackFileSeed(')
j=s.index('\n}\n',i)+3
f=s[i:j]
o='''	payload := make([]byte, maxPackedChunkBytes)
	var decoded []byte'''
n='''	borrowRaw := ma2822BorrowRaw && accept == nil && damaged == nil
	var payload, decoded []byte
	if !borrowRaw {
		payload = make([]byte, maxPackedChunkBytes)
	}'''
assert f.count(o)==1
f=f.replace(o,n)
o='''		buf := payload[:e.stored]
		if _, err := io.ReadFull(r, buf); err != nil {'''
n='''		var buf []byte
		var readErr error
		borrowed := borrowRaw && e.codec == packCodecRaw && int(e.stored) <= r.Size()
		if borrowed {
			buf, readErr = r.Peek(int(e.stored))
			// Match ReadFull's distinction between a missing and truncated payload.
			if readErr == io.EOF && len(buf) > 0 {
				readErr = io.ErrUnexpectedEOF
			}
		} else {
			if payload == nil {
				payload = make([]byte, maxPackedChunkBytes)
			}
			buf = payload[:e.stored]
			_, readErr = io.ReadFull(r, buf)
		}
		if err := readErr; err != nil {'''
assert f.count(o)==1
f=f.replace(o,n)
o='''		logical, err := decodePackPayloadD(e.codec, buf, e.logical, e.sha, decoded, dicts, true)
		if err != nil {'''
n='''		logical, err := decodePackPayloadD(e.codec, buf, e.logical, e.sha, decoded, dicts, true)
		if borrowed {
			// Entire payload was already buffered and neither bytes nor callback can outlive it.
			_, _ = r.Discard(len(buf))
		}
		if err != nil {'''
assert f.count(o)==1
f=f.replace(o,n)+'\n\nvar ma2822BorrowRaw = os.Getenv("MA2822_MODE") == "peek"\n'
Path(b).write_text(s[:i]+f+s[j:])
