# Puts section 16zz27 and its few lines elsewhere into another engine: insert.py PIN OURS THEIRS OUT. The section goes before "17. Lifecycle"; the rest is a diff3.
import subprocess, sys, tempfile, os
pin, ours, theirs, out = sys.argv[1:]
bar = "// " + "=" * 77 + "\n"
t = open(ours).read()
a, b = t.index(bar + "// 16zz27. "), t.index(bar + "// 17. Lifecycle")
with tempfile.NamedTemporaryFile("w", suffix=".go", delete=False) as f:
    f.write(t[:a] + t[b:])
r = subprocess.run(["git", "merge-file", "-p", "--diff3", theirs, pin, f.name], capture_output=True, text=True)
os.unlink(f.name)
m = r.stdout
i = m.index(bar + "// 17. Lifecycle")
open(out, "w").write(m[:i] + t[a:b] + m[i:])
print("conflicts:", m.count("<<<<<<< "))
