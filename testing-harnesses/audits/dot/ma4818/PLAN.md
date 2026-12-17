# MA4818: clean bounded native restore batch mapping

Use one fresh pristine DF123/124 stamp, retaining the studied
MA4808 mapping frontier. Route both existing consumers through
one ordered runner. Restore supplies its pure key mapping on
demand, with unfinished suffix retained across attempts; fork
retains its original eager mapping and passes those results.
Do not alter the wire, admission, retry fingerprint or first
untouched fallback index. Check live signed restore **and** fork,
concurrent writers, reply loss, partial batch mapping/decline,
simulated publication-cut recovery, snapshot reads, normal/race, focused
retire-all and both Linux builds. First-refusal geometry is a
model/control, not a full-operation latency or heap claim.
