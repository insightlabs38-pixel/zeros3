# MA4448: rate-limited loopback confirms a real tradeoff
Same 27 signed range shapes as MA4442, fixed cache budget and byte-exact
responses, with 4 ms/128 MiB/s and 25 ms/64 MiB/s configured remote GET
emulator settings. Shared body-rate scheduler; no public network claims.
Normal trials: zero extra ahead took 3.39–3.84 s vs 2.82–3.12 s with
4 MiB ahead on the first link; 4.09–4.41 s vs 3.85–3.94 s on the second.
Race confirmed the direction and exact signed bytes. Earlier caution
still holds: physical GET bytes rose from 103 MB to 114–115 MB even
though completion time fell. Not p95, not production bandwidth, and
not sufficient alone to change any default.
