# MA4056: repeat the kind-8 storage comparison on ext4

MA4026 verified actual signed CDC and kind-8 objects and measured
kind-8 packed-source read bytes, but its Go fixture stores lived
under the compiler TMPDIR on tmpfs. Do not call their inode blocks
ext4 allocation. Keep the compiler in tmpfs; put just the test
stores in a checked ext4 workspace directory before creating
them. Rebuild the same pinned BF16 wrappers in fresh CDC/model
stores, reclaim, reopen, deep-verify and check exact signed output.
Then MA4058 may change the existing plane span (no new recipe tag)
and measure the same positioned, scattered, and dense cases.
