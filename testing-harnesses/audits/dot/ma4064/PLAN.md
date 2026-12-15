# MA4064: clean combined signed ZN7 range patch

After independent MA4030 and MA4032 qualifications and the
MA4050 factorial, compose copy removal and 256 KiB request-local
carry from pristine DF110/111 and stamp only once. Keep the
older standalone patches. Verify the actual signed all-width
ranges, exact whole reads, tiny bypass, cap, request isolation,
short EOF untouched tail, wrong destination length, and concurrent
requests. Ordinary/race, both Linux builds and exact inverse.
No new container format, cross-request cache, or assumed latency
additivity.
