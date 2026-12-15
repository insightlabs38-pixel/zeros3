# MA3860: dose origin slots in speculative suffix qualification
MA3830 proved exact bytes: correct suffix predictions shift GETs early,
wrong ones increase wire. LR944 predicts a sign change when speculation
can occupy the only available origin slot. Reuse that exact prototype
and the normal signed-client fixture, with a controlled 10 ms origin
service delay and one vs four in-flight response slots. Measure actual
demand completion separately from the full drained wire and never
settle prefetch before demand. Keep both true/false predictions and
uniform holds. Loopback controls are not production latency data.
