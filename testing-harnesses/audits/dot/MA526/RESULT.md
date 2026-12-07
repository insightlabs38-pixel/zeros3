# MA526: initial dense timing concern did not reproduce; a narrow check still matters

41,472 exact physical ranges, four real files, twelve saved-binary processes, and identical input/root/recipe work. No new allocation regime appeared in the 64 KiB lanes. In Gisette 1024 plain, median candidate/alias CPU was 1.005× across four matched process pairs; in dict256 it was 0.960× (one +26% outlier), so neither repeated the initial two-pair concern. HAR561 64 KiB 1.035× and HAR16 64 KiB 1.038×. No dense file meets the hold gate here.

The 4 KiB HAR16 control was not as clean: median 1.145× candidate/alias and 3/4 ratios >1.08, without an allocation move. The implementation does not physically project its narrow recipe, but the compiled path still changed. This is a distinct unresolved finding, not permission to select; forward on the current overlay only as a qualification experiment with a dedicated longer narrow rerun. No assertion that the candidate is safe to enable broadly.
