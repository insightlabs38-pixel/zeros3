from pathlib import Path
p=Path("zeros3.go");s=p.read_text()
old='''		if e.ref.Swap(false) {
			sh.hand++'''
assert s.count(old)==1
p.write_text(s.replace(old,'''		// Insertion holds the write lock; getLocked cannot set this
		// bit concurrently. Avoid a read-modify-write on cold victims.
		if e.ref.Load() {
			e.ref.Store(false)
			sh.hand++'''))
