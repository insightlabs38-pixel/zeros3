# MA3346: keep independent audit stages moving after a local failure

The DF103 launcher now distinguishes a failed test from a
failed shared prerequisite. Once the exact source is hydrated,
an individual stage that exits nonzero (or exits zero without
writing its success marker) is recorded as unfinished. Later
stages still launch. Only successful completion markers
suppress a stage on subsequent resumes.

`bash run-tools/check-df103-resume.sh` uses a disposable directory,
the real attested engine, the exact launcher, and scripted stage
outcomes. The first pass ran all ten stages despite the two
failures. It returned nonzero and reported both. The second
pass ran just those two and succeeded. This tests recovery
orchestration, not persistence while the machine is offline.
