# MA2521: native typed source-describe envelope, without signature changes

Qualify the MA2519 mechanism on real exact release objects. Only JSON
marshaled by the engine's typed response writer can use the direct wrapper;
generic writes fall back to the original envelope. The incumbent
per-envelope response limit is charged before the output is written.
Compare exact body/status in native A/A/B windows and a real signed
descriptor request. Scope is read-only descriptions. Source/destination
parties, signature, status order, fields and JSON bytes are unchanged.

Result: 27 measured arms across three native handler lanes; each lane
matched the stock response byte-for-byte on an actual signed request.
The wide curl build fell from 0.34–0.35 to 0.19 ms; wide CMake fell from
0.90–0.99 to 0.45 ms, using 381 KB allocated instead of 732 KB.
These are handler times, not network times. Four focused and two race
groups passed. A separate valid 952-item fixture returned the same 90-byte
413 body with no partial output on stock and candidate.
