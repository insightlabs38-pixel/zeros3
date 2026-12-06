# LR143 reproduction

On ext4 with 4 KiB filesystem blocks, build code/layout.go and
code/reclaim.go together using Go 1.27.0. Run the resulting binary with
two arguments: an empty scratch directory and a payload input. The
inputs in the report are selected MA216 source and its standalone
binary (hashes in raw/inputs.txt). The code opens only newly created
files and removes them after the case. It fsyncs, marks retired slot
tags, asserts every hole disjoint from survivor extent and tag ranges,
punches, syncs, reopens, verifies exact valid and invalid slots, and
refills. apply_ns includes oracle checking and is not syscall latency.
No unsupported filesystem result is inferred from this ext4 run.

For the pressure model, decompress LR82/raw/native-authentic.trace.gz
and LR82/raw/native-synthetic.trace.gz to TSV and pass both to
code/pressure.py. Exact pages are retained logically and repriced
using one model block per touched byte sector. Whole, segmented,
inline clipped, aligned-tag clipped, and complete-ownership oracle
are separate policies. Generic model exact ownership needs a resident
directory unavailable from unknown existing file data; do not assume
startup can freely discard blocks. Audit measurements tracked
physical ext4 occupancy; the model does not predict allocation
metadata and has no process or power-loss semantics.
