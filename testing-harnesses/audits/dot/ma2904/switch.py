from pathlib import Path
import sys

s = Path(sys.argv[1]).read_text()
k = 'func unmarshalAuthRecord(b []byte) (*authRecord, error) {'
assert s.count(k) == 1
s = s.replace(k,'''var ma2904Mode atomic.Uint32
var ma2904Decoded atomic.Uint64

func unmarshalAuthRecord(b []byte) (*authRecord, error) {
    mode := ma2904Mode.Load()
    ma2904Decoded.Add(1)
    if mode != 0 {
        return ma2898Unmarshal(b, int(mode))
    }
    return ma2904StockDecode(b)
}

func ma2904StockDecode(b []byte) (*authRecord, error) {''',1)
Path(sys.argv[2]).write_text(s)
