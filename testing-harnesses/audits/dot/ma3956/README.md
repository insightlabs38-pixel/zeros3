# MA3956: exact one-stamp metadata verifier memory bundle

Compose only MA3948 owned decoded keys and MA3952 existing input
frame reuse, directly from pristine DF108/109 under one stamp.
Exact frame and decoded-row ownership controls cover both directions
of interaction. Real canonical checkpoint and portable snapshot
also passed. Both digest passes, order, format, wire and comparison
remain unchanged; the prefix, dictionary, buffering and alternate
postorder ideas are not bundled.

Five ordinary, four race groups, Linux amd64/arm64, producer stamp,
and exact forward/inverse application. This proves composition
behavior. Component allocation savings are not summed: MA3958
measures the four factorial arms on real checkpoint files.
