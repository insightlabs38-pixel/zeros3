from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4810-window-") as d:
    trial=Path(d)/"trial.go"
    subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma4806/generate.py"),str(a),str(trial)],check=True)
    s=trial.read_text()
q="""	var records []restoreStep
	if restoreSlabEnabledMA4806 {
		records = make([]restoreStep, len(steps))
	}"""
assert s.count(q)==1
s=s.replace(q,"	records := restorePrepSlab(n, len(steps))")
q="\nvar restoreSlabEnabledMA4806 bool\n"
assert s.count(q)==1
s=s.replace(q,"""
func restorePrepSlab(n, slots int) []restoreStep {
	// Small restores may never reuse a slot. Avoid the slab unless
	// each active slot can retire and be reissued at least once.
	if slots <= 0 || n-slots <= slots {
		return nil
	}
	return make([]restoreStep, slots)
}
""").replace("restoreRecordMA4806", "initRestoreWindowRecord")
b.write_text(s)
