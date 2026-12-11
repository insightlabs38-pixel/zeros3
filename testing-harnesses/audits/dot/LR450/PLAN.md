# LR450: allocate, retain and charge index metadata separately

Study recent primary system accounting and format decomposition
work against MA1212/MA1218. Evaluate build/lookup heap overhead,
resident wire plus array bytes, configured charge, hits and backend
traffic independently. An optional cache keeps one entry even over
the cap today, so don't imply tracked rows bound process memory or
change admission just to improve a single lane.
