# Held-out plan for DF201, written before the data was fetched

Data: `google.golang.org/grpc`, every second minor release from v1.60.0 to v1.76.0 (9), and `k8s.io/client-go`, v0.26.0 to v0.33.0 (8), from proxy.golang.org.
If one is not served, `helm.sh/helm/v3` takes its place. Development used three edited states of parts of Go's own source.

Arms (code/life.py): the pin with sets beside the store, this engine with the same command line, and the pin again. One pass after each release, 3 rounds, order alternating.
Trials (code/trials.py): in the final store of each history one bad 4 KiB block in a file outside packs, 120 per engine; then `protect repair` and `verify -deep`.

Expected:
1. This engine: every trial exact. The pin: at most one in ten (its journal tail may come back from open segments).
2. The generation takes at most 60% of the bytes it covers, and at most 8% of store and sets together, at the end of each history.
3. Server CPU at most 3% above the pin or inside its spread; bytes written at most 12% above.
4. The whole repair takes at most twice as long as `verify -deep` alone.
