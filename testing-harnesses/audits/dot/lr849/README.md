# LR849 · Native publication-unit frames and grouped J2 control

[XLL (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
manages references and crash consistency to remove cross-layer duplicates.
[BtrLog (PVLDB 2026)](https://arxiv.org/pdf/2606.27051)
keeps a recovery window while archiving off the critical path.
[Oxbow (OSDI 2026)](https://www.usenix.org/system/files/osdi26-kim-jongyul.pdf)
separates fsync from background staging. None removes the need for
DF94's checked copy before its own journal/segment durability handoff.

On actual default J1, all 579 authenticated publication units matched
visibility.log byte-for-byte at their recorded offsets. Every shadow
encoding reconstructed the exact frames. An 8 KiB threshold bypassed
all singleton PUT units. Fast DEFLATE reduced the 192-member delete
unit about 38% on CMake, 37% on curl, and 21% on independent keys.
That is unit-only, not journal or whole-store savings; compression
would add work before acknowledgment or require a different lifecycle.

Explicit J2 correctly used the native split path with zero units and
preserved all 576 deleted histories. Its real signed delete journal
spans were about 91/87/101 KB, versus 35/31/45 KB in compact J1 before
charging the J1 unit copy. This is a layout comparison, not a
durability-equivalence or speed claim. Hold unit compression; MA3094
tests the existing compact codec in a shadow grouped J2 fixture.
