from pathlib import Path
p=Path('base/zeros3.go')
s=p.read_text()
a=s.index('func encodePackParity('); b=s.index('// stagePackParityOutput',a)
enc, dec=s[a:b].split('func recoverPackParity(',1)
enc=enc.replace('sideHash, fullHash, bodyHash := sha256.New(), sha256.New(), sha256.New()', '''sideHash, fullHash := sha256.New(), sha256.New()
	bodyEnd := max(0, size-packFooterSize)
	var bodyDigest [sha256.Size]byte
	if bodyEnd == 0 {
		bodyDigest = sha256.Sum256(nil)
	}''')
enc=enc.replace('''			fullHash.Write(block)
			bodyHash.Write(block[:min(int64(len(block)), max(0, size-packFooterSize-off-pos))])''','''			if at := bodyEnd - off - pos; at > 0 && at <= int64(len(block)) {
				fullHash.Write(block[:at])
				// Sum snapshots the state; hashing the footer continues from it.
				fullHash.Sum(bodyDigest[:0])
				fullHash.Write(block[at:])
			} else {
				fullHash.Write(block)
			}''')
enc=enc.replace('bodyHash.Sum(nil)', 'bodyDigest[:]')
enc_more=enc.replace('''	for off := int64(0); off < size; {''','''	var checksumBuf [packParityMembers * sha256.Size]byte
	for off := int64(0); off < size; {''',1).replace('checksums := make([]byte, 0, members*sha256.Size)', 'checksums := checksumBuf[:0:members*sha256.Size]').replace('		clear(blockParity)\n','').replace('			subtle.XORBytes(blockParity, blockParity, block)','''			if pos == 0 {
				copy(blockParity, block)
			} else {
				subtle.XORBytes(blockParity, blockParity, block)
			}''')
dec=dec.replace('''			subtle.XORBytes(blockParity, blockParity, block)
		}
		if missing >= 0 {''','''		}
		if missing >= 0 {
			// The seal still covers every parity byte. Only a damaged stripe
			// needs its verified siblings XORed into that parity.
			for pos := int64(0); pos < span; pos += packParityBlock {
				if pos != missing {
					block := stripe[pos:min(pos+packParityBlock, span)]
					subtle.XORBytes(blockParity, blockParity, block)
				}
			}''')
for name,x,y in [('hash',enc,s[a+len(s[a:b].split('func recoverPackParity(',1)[0]):b]),('xor',s[a:b].split('func recoverPackParity(',1)[0],'func recoverPackParity('+dec),('selected',enc_more,'func recoverPackParity('+dec)]:
	p=Path('tmp')/name/'zeros3.go'
	p.parent.mkdir(parents=True,exist_ok=True)
	p.write_text(s[:a]+x+y+s[b:])
x=Path('tmp/selected/zeros3.go').read_text()
i=x.index('func recoverPackParity('); j=x.index('// stagePackParityOutput',i)
func=x[i:j].replace('stripe, parity := make([]byte, packParityStripe), make([]byte, packParityBlock)','scratch, parity := make([]byte, packParityBlock), make([]byte, packParityBlock)')
start=func.index('\t\tmissing :='); end=func.index('\t\toff += span',start)
func=func[:start]+'''		missing := int64(-1)
		read := func(pos int64) ([]byte, bool, error) {
			block := scratch[:min(packParityBlock, span-pos)]
			_, err := pack.ReadAt(block, off+pos)
			if err != nil && !errors.Is(err, io.EOF) {
				return nil, false, err
			}
			idx := (pos / packParityBlock) * sha256.Size
			return block, err == nil && sha256.Sum256(block) == [sha256.Size]byte(checksums[idx:idx+sha256.Size]), nil
		}
		for pos := int64(0); pos < span; pos += packParityBlock {
			block, good, err := read(pos)
			if err != nil {
				return report, err
			}
			if !good {
				if missing >= 0 {
					return report, fmt.Errorf("pack parity stripe at %d has multiple damaged blocks", off)
				}
				missing = pos
				continue
			}
			if missing >= 0 {
				subtle.XORBytes(blockParity, blockParity, block)
			} else if _, err := out.Write(block); err != nil {
				return report, err
			}
		}
		if missing >= 0 {
			for pos := int64(0); pos < missing; pos += packParityBlock {
				block, good, err := read(pos)
				if err != nil || !good {
					return report, fmt.Errorf("pack changed during bounded recovery at %d: %v", off+pos, err)
				}
				subtle.XORBytes(blockParity, blockParity, block)
			}
			block := blockParity[:min(packParityBlock, span-missing)]
			idx := (missing / packParityBlock) * sha256.Size
			if sha256.Sum256(block) != [sha256.Size]byte(checksums[idx:idx+sha256.Size]) {
				return report, fmt.Errorf("pack parity reconstruction differs at %d", off+missing)
			}
			if _, err := out.Write(block); err != nil {
				return report, err
			}
			for pos := missing + packParityBlock; pos < span; pos += packParityBlock {
				block, good, err := read(pos)
				if err != nil || !good {
					return report, fmt.Errorf("pack changed during bounded recovery at %d: %v", off+pos, err)
				}
				if _, err := out.Write(block); err != nil {
					return report, err
				}
			}
			restored++
		}
'''+func[end:]
p=Path('tmp/bounded/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(x[:i]+func+x[j:])
i=x.index('func recoverPackParity(')
f=x[i:x.index('// stagePackParityOutput',i)]
stock=s[a+len(s[a:b].split('func recoverPackParity(',1)[0]):b]
old='stripe, parity := make([]byte, packParityStripe), make([]byte, packParityBlock)'
new='''stripe := make([]byte, min(size, packParityStripe))
	parity := make([]byte, min(size, packParityBlock))'''
assert old in stock
p=Path('tmp/capped/zeros3.go')
p.parent.mkdir(parents=True,exist_ok=True)
p.write_text(x[:i]+stock.replace(old,new)+x[x.index('// stagePackParityOutput',i):])
