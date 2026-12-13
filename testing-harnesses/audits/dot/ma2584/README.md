# MA2584: test bounded native authority overlap before new wire design

Use the unmodified signed per-object authority protocol with a
real migrated/CDC-retired source, known destination base and 12
separate target keys. Compare existing sequential calls with
caller-owned widths two and four on local HTTP plus an explicit
latency control. Verify exact object bytes and one historical
version per key. Count actual native import/export and transferred
bytes, plus the fallback accounting. Repeated source closure
intentionally stresses redundant uploads across roots. This is not
a whole recursive protocol change or a claim about unrelated keys
with dependency order. Measure whether overlap buys latency at
an unacceptable cost before proposing batching.

First invocation: the serial native arm imported successfully;
naive overlap exposed a confirmed stale-generation rejection
between independent keys using the same data closure. The legacy
binary subcase of the unrelated bundled smoke could not find its
historical Git checkout, so this rerun selects only the pinned
native comparison. Collect all independent initial results next.
Confirm that an expected rejected key retains its original exact
base and version history, then price a serial re-plan only on
that unchanged fixture. This isn't authority to retry arbitrary
user or third-party changes.

All 12 final experiment arms passed exact object/version checks.
At 12 ms request delay, sequential runs took 1.30–1.41 s and
made one 15,971 B native import. Two workers plus controlled
serial recovery took 0.66–0.67 s with two imports; four workers
took 0.40–0.62 s including recovery, but sent four imports
(63,884 actual bytes), and one to two stale-generation conflicts
were observed across parallel lanes. The rejected keys still held
exact base bytes and had no extra version before recovery. Client
success counters miss rejected import traffic. This motivates a
separate leader-first test, not adopting naive overlap.
