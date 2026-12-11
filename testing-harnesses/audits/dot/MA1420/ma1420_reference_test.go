package main
import ("hash/crc32"; "os")

func ma1420FinishStock(b *packBuilder) (string, []packEntry, error) {
	fail := func(err error) (string, []packEntry, error) {
		b.Abort()
		return "", nil, err
	}
	if b.limitHit {
		return fail(errMaintStageBudget)
	}
	index := make([]byte, len(b.entries)*packIndexEntrySize)
	for i, e := range b.entries {
		putPackIndexEntry(index[i*packIndexEntrySize:], e)
	}
	b.w.Write(index)
	if err := b.w.Flush(); err != nil {
		return fail(err)
	}
	bodySHA := b.w.Sum()
	b.w.close()
	b.sum = bodySHA
	var ft [packFooterSize]byte
	putPackFooterV(ft[:], uint64(len(b.entries)), b.off, bodySHA, crc32.Checksum(index, packCRC), b.v2)
	if _, err := b.f.Write(ft[:]); err != nil {
		return fail(err)
	}
	fireTestHook(hookPackBeforeSync)
	if err := b.f.Sync(); err != nil {
		return fail(err)
	}
	fireTestHook(hookPackAfterSync)
	b.done = true
	if err := b.f.Close(); err != nil {
		os.Remove(b.path)
		return "", nil, err
	}
	return b.path, b.entries, nil
}
