# MA4028: attribute actual managed replay allocations

MA4012's Roslyn holdout is a real 7.07 MB CLR assembly, rebuilt
from 9.39 MB of components in 2,472 groups. The cumulative table
removes roughly 20 KB from a 266 MB allocation pass with about
one million calls. Rather than promote an immaterial tweak,
profile actual MGS1 decoding on that assembly and the existing
DEX control. Use stock engine, same-fixture fresh setup-only
processes for profile subtraction, exact rebuilt outputs,
cumulative and flat allocation/object counts, plus decode-only
CPU samples. Repeat the small DEX 64 times per profile and record
counts accordingly; one real large CLR replay per process.
Preserve whole-body digest and work checks. Attribute dominant
calls before scaling or changing the materialization strategy.
