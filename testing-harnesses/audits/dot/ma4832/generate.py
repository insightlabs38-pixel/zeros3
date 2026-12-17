"""Preserve portable bytes callers, test bounded verification for descriptor views."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
src=(Path(__file__).resolve().parent.parent/"ma4830/length_test.go").read_text()
helpers=src[src.index("func canonicalQuotedSize("):src.index("func TestMA4830ExactQuoteLength(")].strip()
old="""if d.Entries == nil {
		return boundedPortableSHA(d)
	}"""
new="""if d.Entries == nil {
		frame, err := encodeSnapshotDescriptor(d)
		if err != nil {
			return zero, err
		}
		return sha256.Sum256(frame), nil
	}"""
assert helpers.count(old)==1
helpers=helpers.replace(old,new)
needle = "func compactPortableSHA(d snapshotDescriptorV1, certified bool)"
assert helpers.count(needle)==1
helpers=helpers.replace(needle, "func compactPortableSHA(d snapshotDescriptorV1)")
before = """		if certified {
			n += len(e.ManifestUUID) + len(e.ManifestSHA256) + 4
		} else {
			n += canonicalQuotedSize(e.ManifestUUID) + canonicalQuotedSize(e.ManifestSHA256)
		}"""
after = """		n += len(e.ManifestUUID) + len(e.ManifestSHA256) + 4"""
assert helpers.count(before)==1
helpers=helpers.replace(before,after)
before = """		if certified {
			row = appendCertifiedRow(row[:0], &d.Entries[i])
		} else {
			row = appendPortableRow(row[:0], &d.Entries[i])
		}"""
after = """		row = appendCertifiedRow(row[:0], &d.Entries[i])"""
assert helpers.count(before)==1
helpers=helpers.replace(before,after)
for w in ("canonicalQuotedSize","quoteCertified","appendCertifiedRow","compactPortableSHA"):
    helpers=helpers.replace(w,w+"MA4832")
def once(x,old,new):
    assert x.count(old)==1,old
    return x.replace(old,new)
q="func (s *Store) decodeStoredSnapshot(data []byte, notePage func([32]byte)) (snapshotDescriptorV1, []byte, error) {"
s=once(s,q,q+"""
	return s.decodeStoredSnapshotMA4832(data, notePage, true)
}

func (s *Store) decodeStoredSnapshotMA4832(data []byte, notePage func([32]byte), needFrame bool) (snapshotDescriptorV1, []byte, error) {""")
q="""	legacy, err := encodeSnapshotDescriptor(d)
	if err != nil || sha256.Sum256(legacy) != i.legacy {"""
s=once(s,q,"""	if boundedPortableViewMA4832 && !needFrame && i.rows >= 4096 {
		// The paged walker above validated the UUID and created the
		// lowercase hex digest itself. It has also checked the row count.
		digest, err := compactPortableSHAMA4832(d)
		if err != nil || digest != i.legacy {
			return d, nil, fmt.Errorf("%w: paged snapshot disagrees with its portable identity", errSnapshotCorrupt)
		}
		return d, nil, nil
	}
"""+q)
s=once(s,"d, _, _, err := s.readSnapshotFrameStat(id)","d, _, _, err := s.readSnapshotFrameNeedMA4832(id, false)")
s=once(s,"d, _, fi, err := s.readSnapshotFrameStat(id)","d, _, fi, err := s.readSnapshotFrameNeedMA4832(id, false)")
q="func (s *Store) readSnapshotFrameStat(id string) (snapshotDescriptorV1, []byte, os.FileInfo, error) {"
s=once(s,q,q+"""
	return s.readSnapshotFrameNeedMA4832(id, true)
}

func (s *Store) readSnapshotFrameNeedMA4832(id string, needFrame bool) (snapshotDescriptorV1, []byte, os.FileInfo, error) {""")
q="""d, legacy, err := s.decodeStoredSnapshot(data, func(sum [32]byte) {
		if paged {
			pages = append(pages, sum)
		}
	})"""
s=once(s,q,"""d, legacy, err := s.decodeStoredSnapshotMA4832(data, func(sum [32]byte) {
		if paged {
			pages = append(pages, sum)
		}
	}, needFrame)""")
s+="\nvar boundedPortableViewMA4832 bool\n"+helpers+"\n"
b.write_text(s)
