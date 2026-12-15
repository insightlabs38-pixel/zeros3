# MA3431: sealed bulk binary identity and descriptor scratch
Standalone DF104/105 patch on `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
Checks the returned digest against the already normalized signed
request bytes and reuses one descriptor scratch. Payload SHA-256,
length/order checks, duplicate detection, verified prefixes, errors,
wire format and publication are unchanged.

Ten ordinary/nine runtime race groups passed, including exact
4,096-record signed output in lowercase and mixed-case forms,
boundary/refusal, negotiation, failed uploads, fetch, replication
and partial repair. Both Linux builds and exact inverse passed.
The interrupted architecture step reused verified stamp,
ordinary and race phases instead of running them again.
[MA3427](../ma3427/README.md) is the separate allocation factorial;
there is no general latency claim.
