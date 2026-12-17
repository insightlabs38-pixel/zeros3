# LR1158: bounded retry guidance must not synchronize clients

[RFC 9110 §10.2.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3)
defines Retry-After as delay seconds or an HTTP date, including
unavailability guidance on 503. [AWS Builders' Library](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)
explains why jitter and a retry budget both matter.
[Galileo, NSDI 2026](https://www.usenix.org/system/files/nsdi26-saxena.pdf)
models load and service perturbations rather than trusting one
observed time series; [Rajomon, NSDI 2025](https://www.usenix.org/system/files/nsdi25-xing.pdf)
studies coordinated overload control across request classes.
Their measured numbers and control policies are not transferred.

The pinned DF124 client has two sequential full-jitter waits around
100 and 200 ms, independent of server Retry-After. On a deterministic
millisecond grid, [the model](model.js) enumerates 20,000 wait pairs.
If temporary unavailability lasts 150 ms, 50.75% of modeled
requests can reach recovery; at 250 ms, 6.63%; above 300 ms, none.
These are artificial outage lengths without RTT or backpressure.

For a separate capacity control, 64 clients share a one-second
hint and an endpoint that can admit two retries per millisecond.
A literal synchronized retry admits two. Adding 0–99 ms of jitter
after the hint admits 60.9 on average with a 1.2 s deadline,
but only 12.8 with a 1.02 s deadline, below the 36.0 from 0–19 ms
jitter in that short window. Neither value estimates ZeroS3 traffic.

Native falsifier: local synthetic admission gate with accurate,
stale, malformed and absent hints, literal versus deadline-bounded
positive jitter, actual signed completion and attempts/cancellation.
Do not add retries, extend the budget, forward untrusted delay
indefinitely, or reinterpret commit and discovery outcomes.
A provider-facing policy needs a real recovery/capacity trace.
