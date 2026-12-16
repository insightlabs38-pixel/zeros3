# Restore sealed source without repeating producer work
Use the exact DF117/118 owner engine and a fully published sealed stage
directory (forward/inverse patches, run.exit, raw/engine.blob). From the
audit root:
`python3 run-tools/restore-sealed-engine.py owner-df117118/upstream/zeros3.go ma4452 ma4452/src/zeros3.go`

The target parent must already exist. Goes through exact owner Git blob,
strict application, expected output Git blob, and byte-exact inverse
before placing a new file. If an exact regular target already exists it
is kept; a differing target or symlink is refused. No tests, builds,
restamps, or Git writes. The smoke restored and independently compared the
clean SQLite, remote cleaner and composed placement engines on this
checkpoint, with an explicit mismatch negative control.
