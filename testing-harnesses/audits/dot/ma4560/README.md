# MA4560: a fully resident over-budget range can block a later prefetch

A real signed loopback backend, a 1 MiB page cache, and a 768 KiB
initially planned range ahead of a disjoint 64 KiB range. With the
first range already resident, stock left the second range entirely to
demand; the experiment moved its one 64 KiB GET to prefetch and
demand made zero GETs. With one hole in the early range, or the early
range cold, both retained the original priority and used one demand
GET. Normal and race bytes matched the source. No extra bytes in these
demanded cases, no WAN/timing result. Leave the generator experimental:
an abandoned reader may now trigger a useful-looking but unused fetch,
and the over-budget presence scan needs a contended warm control.
