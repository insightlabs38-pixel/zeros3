# MA1464: warm-cache controls for the implicit manifest end

Each arm populated a fresh served-cache entry outside the stopwatch. All 16,800 signed GET/range/HEAD responses matched; instrumentation observed no timed manifest parses. Allocated bytes/counts were essentially identical across the warm arms, as expected: the changes target the cold parsed allocation.

Warm timing was mixed; ordinary small requests did not show a consistent improvement and some medians were higher. This comparison toggles the representation inside one test binary, so even its stock arm contains the common method branches. It cannot rule out a warm regression against an entirely unmodified binary. Combined with the small absolute request savings in MA1463, retain the test-only candidate and prioritize the already-qualified byte-identical writer rather than expanding the served representation.
