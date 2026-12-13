# Actual concurrent publication lock holdout

Compare the sealed test sources from MA2738 and MA2741 on the same
frozen 8K-pack inventory. 576 real new and 48 repeated publications
per trace with one/four foreground writers. Both diagnostic builds
measure just before lock request, after acquisition, and just before
unlock with a nonlocking per-call sample slot; record hint rebuild
counts and max build time separately. Two synchronous-build labels
are placebo arms in each balanced block.

Require identical final tier/ID inventory and all 576 byte-exact
reopens. To consider moving the build outside the mutex, require at
least five of six lower four-writer held-p99 values and a paired
median reduction of at least 10%, with placebo context. Reject any
whole-pass CPU >5% or elapsed >8% loss that occurs in five of six
pairs. Report first/max and repeat builds independently. The harness
adds time probes; no timing instrumentation belongs in the patch.
