# Reproduce LR101

Use Go 1.27 in a detached DF44 scratch module with selected source through
MA163 (c679fce201e09f4f0069facd1e5af5c6c6055e3781c43474377f60e8c0e25e33).
Generate instrumented zeros3.go with `python3 code/gen.py BASE`. Install
parts.go.fixture as parts.go plus code/{parts,concurrent,wrapper}_test.go.
Run TestLR101PartPanel and TestLR101ConcurrentParts at P2/P4; mode 0 sorts
under lock, 1 is bitmap, 2 probe + bitmap, 3 snapshot sort outside the lock.
Each single-caller sample contains 12 native calls; logs are raw.
Concatenate raw/p4-*.log in lexical order to recover the original transcript.

For the standalone preview, apply patches/dense-preview.patch to the BASE
or generate via code/preview.py and gofmt. Copy only preview_test.go.
Run TestLR101PreviewAgreement and go vet zeros3.go.
