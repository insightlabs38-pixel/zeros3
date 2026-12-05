# Reproduce MA71

Linux, Go 1.27.0 and a local clone containing DF39. Make this a writable scratch
copy. Matching gofmt is used as an immutable nonexecuted holdout; the other
gzip corpora use deterministic text generation, stdlib encoding, and exact
native CAS/member reads. Source and fixture SHA-256 are checked.

    bash code/reproduce.sh /path/to/zeros3 Exact
    bash code/reproduce.sh /path/to/zeros3 Bench
    bash code/reproduce.sh /path/to/zeros3 Race
    bash code/reproduce.sh /path/to/zeros3 Root

Run the matching A/B rows interleaved on the same two available local cores.
The measured input uses authenticated representations, with no network or device
latency claims. Source I/O counters are logical reads and logical CAS bytes.
The 3,072-frame raw geometry is deliberate and not a typical compressed archive.
Held-back and optional external-corpus gates are not counted as passes.

The composed qualified diff is separate from the ablations. Apply against
the exact source pin or rebase and revalidate. The positions-width experiment
is saved but changes an internal type used by a DF8 test (see companion
mechanical test delta); it was not chosen for the composed patch.
