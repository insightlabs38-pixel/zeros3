# MA3163 — locate real whole-source allocation rather than another copy

MA3156 eliminated about 99% of explicit copying but found no clear
CPU benefit, while a whole 26 MB curl source still allocated about 95 MB.
Attribute the large remainder to actual calling stacks on the same
pinned owner, same consecutive releases and ordinary archive policy.
Require real stored authoritative delta, successful reopen and bytes.
Profile the unchanged stock reader in two exact captures and an
empty-interval control. Report materializer ancestry separately from
worker stacks and unclassified allocation; worker goroutines need not
carry the initiating call in their stack. Do not mistake fixture or
measurement overhead for decoding.

Use one full-rate Go allocation profile with GC barriers before and after
each small capture so cumulative samples are visible, subtract by exact
stack, exclude measurement-stack allocations, and compare the whole interval
against the separately recorded TotalAlloc. Publish top allocator names
and covered bytes, not timings (profiling perturbs them). Select a further
optimization only if those fingerprints explain a material share.
