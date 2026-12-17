from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func restoreNamespaceBatches(")
j=s.index("\n// replicateAuthorityNamespace",i)
m=s[i:j]
q="\tn := len(show.Entries)"
assert m.count(q)==1
m=m.replace(q,"""	if restoreMapWindowMA4808 {
		c := &nsBatchClient{cfg: cfg.Dest, token: newUUIDv7(), epoch: dst.NamespaceBatchEpoch}
		base := nsBatchRequest{Op: "restore", Snapshot: cfg.SnapshotID, Session: snapSession, DestBucket: cfg.Dest.Bucket}
		return runRestoreMappedMA4808(len(show.Entries), min(nsBatchWidth, dst.NamespaceBatch),
			func(i int) (nsBatchEntry, error) {
				src := show.Entries[i].Key
				key, err := namespaceDestKey(show.SourcePrefix, cfg.DestPrefix, src)
				if err != nil {
					key = ""
				}
				return nsBatchEntry{Source: src, Dest: key}, err
			},
			func(items []nsBatchEntry) (nsBatchReply, error) { return c.send(base, items) },
			func(item nsBatchEntry, o nsBatchOutcome) {
				if o.Stage == "done" {
					result.add(item.Source, item.Dest, nsBatchStats(o), nil)
				} else {
					result.add(item.Source, item.Dest, syncStats{}, nsRestoreError(o, cfg.Dest.Bucket, item.Dest))
				}
			},
			func(item nsBatchEntry, err error) {
				if item.Dest == "" {
					result.Failed++
					result.Failures = append(result.Failures, nsReplicateFailure{Key: item.Source, Err: err})
					return
				}
				result.add(item.Source, item.Dest, syncStats{}, fmt.Errorf("restore: %w", err))
			})
	}
	n := len(show.Entries)""")
s=s[:i]+m+s[j:]
s+="""

var restoreMapWindowMA4808 bool

func runRestoreMappedMA4808(n, width int, mapping func(int) (nsBatchEntry, error),
	send func([]nsBatchEntry) (nsBatchReply, error),
	settle func(nsBatchEntry, nsBatchOutcome), fail func(nsBatchEntry, error)) int {
	capacity := min(n, width)
	type row struct {
		item nsBatchEntry
		err error
	}
	window := make([]row, 0, capacity)
	items := make([]nsBatchEntry, 0, capacity)
	pos := 0
	consume := func(k int) {
		copy(window, window[k:])
		clear(window[len(window)-k:])
		window = window[:len(window)-k]
		pos += k
	}
	for pos < n {
		for len(window) < width && len(window) < n-pos && (len(window) == 0 || window[len(window)-1].item.Dest != "") {
			item, err := mapping(pos + len(window))
			window = append(window, row{item: item, err: err})
		}
		if window[0].item.Dest == "" {
			fail(window[0].item, window[0].err)
			consume(1)
			continue
		}
		for _, next := range window {
			if next.item.Dest == "" {
				break
			}
			items = append(items, next.item)
		}
		reply, err := send(items)
		if errors.Is(err, errNSBatchUnsupported) {
			return pos
		}
		k := 0
		if err == nil {
			for ; k < len(reply.Items) && reply.Items[k].Stage != "skip"; k++ {
				settle(items[k], reply.Items[k])
			}
		}
		if k == 0 {
			if err != nil {
				err = fmt.Errorf("namespace batch outcome unknown: %w", err)
			} else {
				err = errors.New("namespace batch attempted no entry")
			}
			for _, item := range items {
				fail(item, err)
			}
			k = len(items)
		}
		clear(items)
		items = items[:0]
		consume(k)
	}
	return n
}
"""
b.write_text(s)
