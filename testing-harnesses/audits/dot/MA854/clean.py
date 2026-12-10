from pathlib import Path
s=Path("ma851/source/zeros3.go").read_text()
old="\trd := startRepStreamSized(src, produce, rng.end-rng.start+1)"
assert s.count(old)==1
s=s.replace(old,"""	// Prefer the existing batching policy for whole or large reads.
	// A short verified range can allocate only its expected output.
	hint := int64(0)
	if n := rng.end - rng.start + 1; !whole && n > 0 && n < repStreamPiece {
		hint = n
	}
	rd := startRepStreamSized(src, produce, hint)""",1)
Path("ma854/source/zeros3.go").write_text(s)
