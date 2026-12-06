from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('// bundleChunkScratch grows')
j=s.index('func bundleReadFull(',i)
s=s[:i]+s[j:]
a='''	var uniqueBytes int64
	for _, c := range plan {
		uniqueBytes += int64(c.length)
	}'''
b='''	var uniqueBytes int64
	var maxLogical uint32
	for _, c := range plan {
		uniqueBytes += int64(c.length)
		maxLogical = max(maxLogical, c.length)
	}'''
assert s.count(a)==2
s=s.replace(a,b)
a='''		payload = bundleChunkScratch(payload, int(stored))
		if codec != bundleCodecRaw {
			decoded = bundleChunkScratch(decoded, int(logical))
		}
		if err := bundleReadChunkPayload(hr, payload, sum); err != nil {'''
b='''		// The checked manifest plan bounds every stored payload by its logical
		// length. Allocate each buffer only at first use, without growth copies.
		if payload == nil {
			payload = make([]byte, min(int(maxLogical), cdcMaxChunkSize))
		}
		if codec != bundleCodecRaw && decoded == nil {
			decoded = make([]byte, min(int(maxLogical), cdcMaxChunkSize))
		}
		if err := bundleReadChunkPayload(hr, payload[:stored], sum); err != nil {'''
assert s.count(a)==2
s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
