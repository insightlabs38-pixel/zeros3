# MA5038 ordinary: ordered ext4 unlink failure and exact retry

The pristine-owner ready-first candidate kept the first-error behavior
in an actual disposable ext4 fixture. The first ready file was
unlinked (7 bytes recorded), the next real remove failed, and no
later or unswapped path disappeared. After releasing the fixture
obstruction, retry unlinked the remaining two ready paths (24 bytes)
and left the unswapped record and file intact.

All 121 comparison pairs, including deliberately prefix-related
future tier names, matched original concatenation order. The five
focused ordinary groups also passed held-reader, descriptor-cache,
ordinary merge crash and isolated-maintenance crash controls. No
file-descriptor handling, durability or lock semantics changed.
Focused race and both Linux builds remain active. No whole-GC timing
claim from the setup-only benchmark.
