from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func verifyPackExact(')
b=s.index('\n\t// Record runs',a)
pre,body=s[a:b].split('\n',1)
f=pre+'''
	return verifyPackExactIndex(path, entries, bodySHA, nil)
}

// verifyPackExactIndex may borrow the writer's immutable encoded index.
// It still compares every byte read back, in a fixed-size scratch window.
func verifyPackExactIndex(path string, entries []packEntry, bodySHA [32]byte, index []byte) (packInfo, error) {
'''+body
x=f.index('\tindex := make(')
f=f[:x]+'''	indexBytes := len(entries) * packIndexEntrySize
	footerOff := int64(indexOff) + int64(indexBytes)
	if info.size != footerOff+packFooterSize {
		return info, errors.New("pack: staged file length is wrong")
	}
	if index != nil && len(index) != indexBytes {
		return info, errors.New("pack: staged index disagrees with the records written")
	}
	const indexRows = (32 << 10) / packIndexEntrySize
	scratch := make([]byte, max(packFooterSize, min(indexBytes, indexRows*packIndexEntrySize)))
	checkFixed := func(name string, off int64, want []byte) error {
		have := scratch[:len(want)]
		if _, err := f.ReadAt(have, off); err != nil {
			return fmt.Errorf("pack: re-reading staged %s: %w", name, err)
		}
		if !bytes.Equal(have, want) {
			return fmt.Errorf("pack: staged %s differs from what was written", name)
		}
		return nil
	}
	var header [packHeaderSize]byte
	putPackHeader(header[:])
	if err := checkFixed("header", 0, header[:]); err != nil {
		return info, err
	}
	var encoded []byte
	if index == nil {
		encoded = make([]byte, min(indexBytes, indexRows*packIndexEntrySize))
	}
	var crc uint32
	for lo := 0; lo < len(entries); lo += indexRows {
		hi := min(len(entries), lo+indexRows)
		from, to := lo*packIndexEntrySize, hi*packIndexEntrySize
		var want []byte
		if index != nil {
			want = index[from:to]
		} else {
			want = encoded[:to-from]
			for i := lo; i < hi; i++ {
				putPackIndexEntry(want[(i-lo)*packIndexEntrySize:], entries[i])
			}
		}
		crc = crc32.Update(crc, packCRC, want)
		if err := checkFixed("index", int64(indexOff)+int64(from), want); err != nil {
			return info, err
		}
	}
	var footer [packFooterSize]byte
	putPackFooter(footer[:], uint64(len(entries)), indexOff, bodySHA, crc)
	if err := checkFixed("footer", footerOff, footer[:]); err != nil {
		return info, err
	}
'''
s=s[:a]+f+s[b:]
a=s.index('func (m *segMgr) seal(')
s=s[:a]+s[a:].replace('verifyPackExact(seg.path, seg.entries, bodySHA)','verifyPackExactIndex(seg.path, seg.entries, bodySHA, index)',1)
p.write_text(s)
