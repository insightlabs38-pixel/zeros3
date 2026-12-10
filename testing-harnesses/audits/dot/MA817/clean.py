from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
old='''		// Predefined tables are shared across concurrent parser/replay calls.
		// Publish their encoding indexes fully initialized.
		t.initEnc()
		repZSpredTables[i] = t'''
new='''		// Predefined tables are shared across concurrent parser/replay calls.
		// Publish both indexes so prev never mutates them after init.
		t.initEnc()
		t.initInv()
		repZSpredTables[i] = t'''
assert s.count(old)==1
p.unlink();p.write_text(s.replace(old,new))
