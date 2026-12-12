# MA1847: Bound duplicate dictionary coverage matches in DF79

Standalone tested patch against DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`.
The coverage bitmap claims each context position once, **after** exact
byte comparison. Repeated matches no longer append another work item.
Once the byte bitmap is full, later feeds do not scan for repeats; their
source record read, decode and hash checks still execute. Partial
coverage and exact record-joint checks keep their existing behavior.
No format change or second lookup table.

Four focused tests (including producer identity), three race checks,
and Linux amd64/arm64 builds passed after zero-fuzz exact application.
The gates include concurrent boundary/joint tests, native preset keep,
and refusal to keep contexts containing bytes found only in deleted data
in both cold and hot fixtures. No full-suite claim.

See the separate full-operation evidence in [MA1840](../MA1840/) and
[MA1843](../MA1843/). Their allocation gains are workload-specific;
this standalone qualification establishes behavior, not RSS or latency.
