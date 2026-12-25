# 521: F23-I005 controlled ordinary shared-link pacing reference
DF155 native ordinary owned loopback S3-compatible endpoint, two local stores with different prefixes sharing one local shaped link; bulk multi-pack recall vs ordinary foreground 16KiB ranges, exact full bodies and deep verification. Test-only control of existing scan window (4MiB stock versus512KiB), no production pacing policy. Proxy serializes actual response chunks at8MiB/s with20ms per GET delay; deliberate application-level shared-byte simulation, not real WAN or TCP equivalence. Fixed 32 foreground offers, record service and offered sojourn p95, overlap and complete bulk bytes/time, actual GET count/bytes. Local fixture credentials only, no real external endpoint, no weakening of remote or local verification. 


Exact original historical artifact sha256: 1d1cdc4a85266b483efacc863b129d588a2849be2606117b5fc92ee24133a13d. Independent study or checkpoint; not a cumulative patch.
