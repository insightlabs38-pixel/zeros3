# MA3018 · Cancel unused peer read on a definitive A error

On a signed local missing-A test, waiting for a deliberately slow
B took 126.6 ms before headers and 134.8 ms in a partial body.
Returning A's original error and canceling B took medians of
0.39 ms and 4.34 ms, respectively. This characterizes the
controlled delay, not general network latency. All 24 error
attributions were exact and all 12 candidate peer requests
observed cancellation after having begun.

Normal parallel reads, both A-only and B-only errors, two
independent servers, and credential separation passed.
Success output and descriptor validation are unchanged.
A cancelable request context is local to the unused caller;
no extra peer calls or altered certificate/signature behavior.
