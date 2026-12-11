# MA1244: price a bounded foreground reserve separately

MA1238 reduced GETs with actual-size charging but worsened narrow-read
tails under the 3 ms origin control. Test whether leaving one or two
of the existing eight request slots unavailable to the known background
scan packs fixes that tradeoff. Compare stock, actual-size charge with
no reserve, one reserve, and two reserve across mixed and background-
only lanes. No foreground priority is granted by request/query input:
the test-only runner identifies its owned physical scan URLs before
measurement. Scope no retries/stat changes, production patches, or
external traffic.
