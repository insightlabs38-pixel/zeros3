from pathlib import Path
import sys
p=Path("zeros3.go")
s=p.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
v=sys.argv[1]
if v=="buffer":
    a="""	r := bufio.NewReaderSize(io.NewSectionReader(f, start, end-start), journalReadBuffer)
	offset, lastSeq := start, previous"""
    b="""	if start == end {
		return journalScan{ValidEnd:start,LastSeq:previous,LastStart:-1,Size:end}, nil, nil
	}
	nread := int(max(16, min(int64(journalReadBuffer), end-start)))
	r := bufio.NewReaderSize(io.NewSectionReader(f, start, end-start), nread)
	offset, lastSeq := start, previous"""
    edit(a,b)
elif v=="borrow":
    a="""		var rest []byte
		if keep {
			rest = make([]byte, int(plen)+4)
		} else {
			if cap(scratch) < int(plen)+4 {
				scratch = make([]byte, max(int(plen)+4, 2*cap(scratch)))
			}
			rest = scratch[:int(plen)+4]
		}
		if _, rerr := io.ReadFull(r, rest); rerr != nil {
			return sc, nil, fmt.Errorf("journal: read failed at offset %d: %w", offset+journalHeaderSize, rerr)
		}
		payload := rest[:plen]"""
    b="""		var rest, payload []byte
		need := int(plen)+4
		if !keep && r.Buffered() >= need {
			// These calls neither refill the reader nor overwrite its storage.
			// The callback may borrow this row, never later buffered bytes.
			rest, _ = r.Peek(need)
			_, _ = r.Discard(need)
			payload = rest[:plen:plen]
		} else {
			if keep {
				rest = make([]byte, need)
			} else {
				if cap(scratch) < need {
					scratch = make([]byte, max(need, 2*cap(scratch)))
				}
				rest = scratch[:need]
			}
			if _, rerr := io.ReadFull(r, rest); rerr != nil {
				return sc, nil, fmt.Errorf("journal: read failed at offset %d: %w", offset+journalHeaderSize, rerr)
			}
			payload = rest[:plen]
		}"""
    edit(a,b)
elif v=="compare":
    a=s.index("func nsCmpBS(")
    b=s.index("\nfunc (t *nsTable) page(",a)
    s=s[:a]+"""func nsCmpBS(b []byte, s string) int {
	return bytes.Compare(b, []byte(s))
}
"""+s[b:]
elif v=="wide":
    a="""	n := min(len(b), len(s))
	for i := 0; i < n; i++ {
		if b[i] != s[i] {"""
    b="""	n := min(len(b), len(s))
	i := 0
	if n >= 16 {
		for i+8 <= n {
			x := binary.BigEndian.Uint64(b[i:])
			// Exactly eight bytes; no large string conversion in this path.
			y := binary.BigEndian.Uint64([]byte(s[i:i+8]))
			if x != y {
				return cmp.Compare(x, y)
			}
			i += 8
		}
	}
	for ; i < n; i++ {
		if b[i] != s[i] {"""
    edit(a,b)
elif v=="keys":
    edit("""	nr := len(p.restarts) / 4
	var key, prev []byte
	rows := 0""","""	nr := len(p.restarts) / 4
	var scratch, last [96]byte
	key, prev := scratch[:0], last[:0]
	rows := 0""")
elif v=="opengc":
    edit("const openGCPercent = 400", """const openGCPercent = 400

// GOGC is process-wide. Overlapping opens share one elevation and only
// the final one restores the caller's previous setting.
var openGCState struct {
 sync.Mutex
 inFlight, previous int
}

func beginOpenGC() {
 openGCState.Lock()
 if openGCState.inFlight == 0 {
  openGCState.previous = debug.SetGCPercent(openGCPercent)
 }
 openGCState.inFlight++
 openGCState.Unlock()
}

func endOpenGC() {
 openGCState.Lock()
 openGCState.inFlight--
 if openGCState.inFlight == 0 {
  debug.SetGCPercent(openGCState.previous)
 }
 openGCState.Unlock()
}""")
    edit("defer debug.SetGCPercent(debug.SetGCPercent(openGCPercent))", "beginOpenGC()\n defer endOpenGC()")
else:
    raise ValueError(v)
p.write_text(s)
