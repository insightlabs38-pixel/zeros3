# MA3356: shared frame publication can reverse eager read counts

A hosted event model compared the same eight-job cap for
stock checked-in-order reads, mark-all-then-read, and an
immediate shared-cache recheck. An external publication can
make the selected frames available while an earlier read is
still being issued.

Of 86,016 generated arrival schedules, eager selection made
more speculative calls in 20,794, less in 16,080, and the
same in 49,142. The extreme case reads eight versus one,
including seven duplicate payloads. These frequencies are
from deliberately constructed schedules, not observed
production frequencies, and one model tick is not latency.

MA3348 still skips useless endpoint searches and local
singleton acquisition. Its shared selection must be priced
separately before choosing a default. MA3357 uses actual
DF103 frames and deterministic shared-pool publication.
