# MA2863 — Hold out complete reopen at intermediate run coverage

MA2860's native guidance is dense only: current gate reopens the same
4,096 packs about 14% CPU faster when all are covered, but just parity
when 128 are covered. Keep payloads and pack geometry unchanged and
vary the number of valid persisted runs through 0/128/2,048/3,072/4,096.
At each coverage point, repeat exact signed range checks and deep verify.
Approximate pack overlap by counting descriptors only for gating;
qualification must still prove identity and complete row accounting.
