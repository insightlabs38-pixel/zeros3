from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
i=s.index('func verifyPackFileSeed(')
j=s.index('// verifyPackExact gates',i)
a=s[i:j]
assert a.count('1<<20)')==1 and a.count('make([]byte, maxPackedChunkBytes)')==2
a=a.replace('''	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), body), 1<<20)''','''	readCap := 1 << 20
	if ma653Variant & 1 != 0 {
		readCap = int(min(int64(readCap), info.size-packFooterSize))
	}
	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), body), readCap)''')
a=a.replace('''	payload := make([]byte, maxPackedChunkBytes)''','''	storedCap, decodedCap := maxPackedChunkBytes, maxPackedChunkBytes
	if ma653Variant & 2 != 0 {
		storedCap, decodedCap = 0, 0
		for _, e := range entries {
			storedCap = max(storedCap, int(e.stored))
			if isBlockedCodec(e.codec) || e.codec == packCodecDeflate || e.codec == packCodecPreset {
				decodedCap = max(decodedCap, int(e.logical))
			}
		}
	}
	payload := make([]byte, storedCap)''')
a=a.replace('e.codec != packCodecRaw && decoded == nil {\n\t\t\tdecoded = make([]byte, maxPackedChunkBytes)', 'e.codec != packCodecRaw && decoded == nil && decodedCap > 0 {\n\t\t\tdecoded = make([]byte, decodedCap)')
assert 'make([]byte, maxPackedChunkBytes)' not in a
Path(argv[2]).write_text(s[:i]+'var ma653Variant uint8\n\n'+a+s[j:])
