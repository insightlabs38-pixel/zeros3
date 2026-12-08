from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='var lr302ReloadCalls, lr302OpenedIndexes, lr302InventoryNanos atomic.Int64'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr302Skipped, lr302Fixed atomic.Int64')
a='\t\tlr302Before.Add(1)'
assert s.count(a)==1
s=s.replace(a,'''		if locFixedPrefix(s.packSnap().levels) != 0 {
			lr302Fixed.Add(1)
		}
		lr302Before.Add(1)''')
Path(sys.argv[2]).write_text(s)
