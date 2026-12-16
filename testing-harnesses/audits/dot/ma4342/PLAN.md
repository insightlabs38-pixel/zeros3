# MA4342: directory sync discovery, separate from replication
Profile a safe already-normalized prefix slice with original
filepath.Rel fallback, and avoid relative-path work for directory
entries with no output. Keep one existing WalkDir and exact
depth-first traversal, path representations, error handling and
file/symlink/special-file decisions. Compare absolute, relative,
dot, trailing and parent-normalized roots, symlink roots, missing
roots and a real Linux FIFO. Benchmark isolated warm filesystem
discovery, not signed sync throughput.
