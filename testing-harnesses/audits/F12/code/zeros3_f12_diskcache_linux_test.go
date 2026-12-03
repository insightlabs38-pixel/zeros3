package main

// F12 overlay (audit evidence, not engine code): how many file handles does
// the remote disk page cache keep open? Each remote object gets its own file,
// kept open until the object is evicted by bytes, so sparse reads across many
// objects hold one handle per object, up to limit/(16 KiB + 8) of them.
// Copy next to zeros3.go at the audited source; runs only with ZEROS3_F12_DISKCACHE=1.

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestF12RemoteDiskCacheHandles(t *testing.T) {
	if os.Getenv("ZEROS3_F12_DISKCACHE") == "" {
		t.Skip("set ZEROS3_F12_DISKCACHE=1")
	}
	var lim syscall.Rlimit
	mustOK(t, syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim))
	dir := t.TempDir()
	var stats remoteStats
	c := openRemoteDiskCache(dir, remoteDiskCacheBytes, &stats) // the default bound (1 GiB unless ZEROS3_REMOTE_DISK_CACHE_MIB)
	defer c.close()
	page := make([]byte, remotePageBytes)
	objects := 8000
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_F12_DISKCACHE_N")); err == nil {
		objects = v
		page = page[:1] // the slot is accounted in full; a short write keeps the test's disk use small
	}
	start := time.Now()
	for i := range objects { // one page of each of many remote objects, as sparse reads do
		c.put(remoteDiskName("root", fmt.Sprintf("obj%06d", i), "sha"), 0, page)
	}
	elapsed := time.Since(start)
	open := f12OpenFDsUnder(dir)
	other := "ok"
	if f, err := os.CreateTemp(t.TempDir(), "other"); err != nil {
		other = err.Error() // any other open in the process (journal, pack, socket) fails the same way
	} else {
		f.Close()
	}
	t.Logf(`{"limit_bytes":%d,"page_bytes":%d,"objects":%d,"open_cache_fds":%d,"max_files_at_limit":%d,"rlimit_nofile":%d,"used_bytes":%d,"evictions":%d,"put_s":%.3f,"other_open":%q}`,
		remoteDiskCacheBytes, remotePageBytes, objects, open, remoteDiskCacheBytes/(remotePageBytes+8), lim.Cur, c.bytes(), stats.DiskEvictions.Load(), elapsed.Seconds(), other)
}
