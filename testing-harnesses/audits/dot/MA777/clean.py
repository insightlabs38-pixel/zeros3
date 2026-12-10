from pathlib import Path
import sys
src,dest=map(Path,sys.argv[1:])
s=src.read_text().replace('var ma777Hint bool\n\n','')
s=s.replace('func ma777ReadHint(','''// readSnapshotBoundedFromStat uses the existing snapshot stat only as a
// bounded allocation hint. EOF and the read limit still govern the bytes.
func readSnapshotBoundedFromStat(''')
old='''		if ma777Hint {
			data, err = ma777ReadHint(path, fi, maxSnapshotPayload+snapshotHeaderSize+4)
		} else {
			data, err = readBoundedFile(path, maxSnapshotPayload+snapshotHeaderSize+4)
		}'''
assert s.count(old)==1
dest.write_text(s.replace(old,'		data, err = readSnapshotBoundedFromStat(path, fi, maxSnapshotPayload+snapshotHeaderSize+4)'))
