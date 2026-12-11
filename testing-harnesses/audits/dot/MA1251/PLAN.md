# MA1251: borrow idle foreground reserve without preempting in-flight GETs

MA1247 classifies a mixed read and scan on the same physical remote
body, but a static reserve gives back some scan throughput. Compare
stock, charge-only, one/two static slots and one test arbiter that
lets background use the whole cap while no foreground acquire is
waiting. Once foreground waits, block new background acquisitions
above the static two-slot floor. Never preempt an admitted GET.
Use the actual signed same-pack fixture at 3/12 ms and isolated scans
at 12 ms. The diagnostic covers these internal scan/foreground GET
contexts only; no production QoS or starvation claim.
