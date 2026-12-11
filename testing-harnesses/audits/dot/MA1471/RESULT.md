# MA1471: single-flight experiment for simultaneous cold preset reads

The experimental flight coordinates overlapping, valid reads of the same preset for one data pack. Its owner runs the original complete index and dictionary lookup; successful waiters reuse that same proof as the ordinary cache would. On a reported owner error, waiters use their original independently verified load. No pack validation or cache admission limit changed. All 580 timed authorized GETs returned exact payload bytes; the manifest cache was already warm.

With no injected delay, the median number of dictionary loads on 4/8/16-client bursts was two in stock versus one in the experiment. Wall time was mixed. Adding **1 ms of test-only delay** widened the overlap: all 16 clients otherwise revalidated the index, reading **854,912→53,432 layout bytes** with coordination, and burst median time was 2.27→1.45 ms. Treat the delayed lane as a mechanism check, not deployment performance.

Keep this as a concurrency experiment. A stable default requires race/overlap controls with more than one active pack and careful handling of cancellation or a stalled owner; the single-client and fast local timing do not establish a broad latency win.
