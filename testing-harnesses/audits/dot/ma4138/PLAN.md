# MA4138: duplicate bytes at distinct CLR method offsets

MA4108 counted no shared offsets in 40,910 real Roslyn methods.
That does not bound duplicate content at different offsets. Measure
exact whole method-body byte duplicates after safe parsed geometry
on the same compiler plus three other official pinned NuGet DLLs:
CodeAnalysis Common, Newtonsoft.Json, and System.Text.Json (never loaded).
Price whole-lane or 64/256 KiB local pools with compressed unique bodies,
lengths and per-method IDs, against equally grouped compress/reserialize
of every body. Independently rebuild each body from the coded IDs;
count skipped opaque/shared/overlapping bodies. This tests exact bytes
and candidate lane size, not actual CLR recipe format or serving latency.
Keep only if it beats independent DEFLATE after index costs in holdouts.
