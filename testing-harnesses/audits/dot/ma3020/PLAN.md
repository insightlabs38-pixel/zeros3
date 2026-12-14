# MA3020 · Seal early object-A error handling

Strip the MA3018 test switch. Propagate only B's cancellable
context; preserve A's original error wrapping, don't wait for
B when A fails, and join B before inspecting its result on
success. Run signed body/header cancellation, shared registry
credential separation, success, both failure roles and
parallel reads with race, both architectures and exact reapply.
This remains independent of MA3017's diff arithmetic.
