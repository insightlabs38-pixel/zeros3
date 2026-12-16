# MA4356: clean normalized-prefix directory discovery shortcut

Only skip repeated relative-path parsing when the normalized
root prefix exactly matches a descendant. Preserve the original
filepath.Rel fallback, also for directories. Stock comparison
includes absolute, relative, dot, parent-relative, trailing slash,
normalization, missing path, FIFO, symlink and directory-alias
roots. No change to which entries WalkDir observes, processing
order or synchronization.

Normal/race genuine signed directory cases cover nested,
Unicode, deterministic paths, source separators and skips.
One exact producer stamp, both Linux builds and verified
patch/reverse. [MA4342](../ma4342/README.md) separately measured
three warm walks across 1,025 files per arm, with process CPU
10.27 → 7.03 ms, six of six paired wins, and no upload claim.
