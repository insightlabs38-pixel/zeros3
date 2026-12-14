# MA3038 · Isolate shared-base typed rows in actual repeat import

MA3035 sped native verification of shared delta-base manifests.
MA3036 rejected typed incoming rows in real repeat import,
but it did not test the distinct base-reader change. Compare
the MA3035 base path alone on warmed packed repeat import with
the unmodified incoming path. Exact import report and portable
restore remain mandatory. Full import is the negative control.
Do not combine with the held incoming typed/scratch changes.
