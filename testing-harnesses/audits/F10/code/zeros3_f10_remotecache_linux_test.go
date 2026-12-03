//go:build linux

package main

// F10 audit overlay (not part of the engine): what the remote page cache on
// disk (remote-cache/) allocates against what it accounts. No remote endpoint
// is contacted; pages are put into the cache directly, as fill() does after a
// GET. A slot is remotePageBytes+8 bytes at offset idx*slot, so slots are not
// block aligned: an isolated page touches one more filesystem block than its
// bytes need. Rows are printed with prefix F10_RCACHE and appended to
// ZEROS3_F10_OUT when set.
import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func f10DirAlloc(dir string) (n int64) {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		n += allocatedBytes(filepath.Join(dir, e.Name()))
	}
	return n
}

func TestF10RemoteDiskSlots(t *testing.T) {
	page := bytes.Repeat([]byte{0x5a}, int(remotePageBytes))
	// One object, 256 pages, at increasing distance between cached pages.
	for _, stride := range []int64{1, 2, 4, 64} {
		dir := t.TempDir()
		var st remoteStats
		c := openRemoteDiskCache(dir, 1<<30, &st)
		const pages = 256
		for i := range int64(pages) {
			c.put("obj.rpc", i*stride, page)
		}
		used, alloc := c.bytes(), f10DirAlloc(dir)
		c.close()
		re := openRemoteDiskCache(dir, 1<<30, &st)
		f10Emit(t, "F10_RCACHE", map[string]any{"case": "one-object", "stride_pages": stride, "pages": pages,
			"data_bytes": pages * remotePageBytes, "accounted_bytes": used, "allocated_bytes": alloc,
			"allocated_over_data": float64(alloc) / float64(pages*remotePageBytes),
			"accounted_after_reopen": re.bytes()})
		re.close()
	}
	// At the bound: 4 MiB limit, objects of 64 scattered pages (stride 4)
	// arriving one after another, as a scan of many cold packs would.
	for _, stride := range []int64{1, 4} {
		dir := t.TempDir()
		var st remoteStats
		const limit = 4 << 20
		c := openRemoteDiskCache(dir, limit, &st)
		peak := int64(0)
		for obj := range 32 {
			name := fmt.Sprintf("o%02d.rpc", obj)
			for i := range int64(64) {
				c.put(name, i*stride, page)
				peak = max(peak, f10DirAlloc(dir))
			}
		}
		f10Emit(t, "F10_RCACHE", map[string]any{"case": "bound", "stride_pages": stride, "limit_bytes": limit,
			"accounted_bytes": c.bytes(), "allocated_bytes": f10DirAlloc(dir), "peak_allocated_bytes": peak,
			"peak_over_limit": float64(peak) / limit, "disk_writes": st.DiskWrites.Load(), "disk_evictions": st.DiskEvictions.Load()})
		c.close()
	}
}
