# DF204 held-out plan (written before the inputs were fetched)

Development used parts of the Go source tree with synthetic edits, and small synthetic roots (code/micro_test.go.txt).

**Inputs**, from PyPI: sympy 1.12.1, 1.13.0, 1.13.3, 1.14.0 (wheels: ~1500 files each) as releases of a dataset, and jupyterlab 4.2.0, 4.2.5, 4.3.0, 4.3.5
(wheels), each made into an ext4 image of 160 MiB by code/images.sh, with a list of its files and their digests as metadata.

**Two applications** (code/lab_common_test.go.txt), each a server on loopback with a client that goes from release to release:
1. *dataset*: a file tree and the object `dataset.json`, which names the release and the tree's generation.
2. *image*: a volume, a tree with `contents.json`, and `image.json`, which names both generations.

**Arms**
- *separate* (what the pin has): the live tree or volume gets its next generation, then the metadata, then the pointer.
- *prepared*: the next generation is made in a fork, and one transaction publishes it from there with metadata and pointer; the fork is deleted.
- *separate* on the pin's build, as a control of the unchanged paths.

**Measured** per transition: wall time until all is published, CPU of the process (client and server), bytes to the device (`/proc/self/io`), allocated size,
latency of the transaction alone; allocated size after maintenance. Three rounds, arms interleaved, order rotated, medians. Every file and image is compared
with its source after each transition, `verify -deep` at the end. One more round per arm runs with an observer over HTTP: a look counts as mixed if the
pointer is the same before and after, and a head is another generation than it names.

**Expected**: (1) mixed looks in most transitions of *separate*, none in *prepared*. (2) Wall time of *prepared* at most 1.15 of *separate*. (3) Written at
most 1.10. (4) Settled size within 1%. (5) *separate* within the spread of the pin's or 5%. (6) The transaction by itself below 15 ms at the
median, though the generations differ in size.
