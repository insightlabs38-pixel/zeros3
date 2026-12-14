# MA2911 · Normal native typed scratch proof

Clean single scanner implementation passed all eight focused normal
groups, including group scanning, fault/lifecycle and exact producer
identity. The 24,000-pin ext4 retired cohort reproduced three
compactions, 4,710,511 reported reclaimed bytes, 230,400 copied
bytes, the same group tree and 48 exact signed survivors. A
shortening/reusing row-buffer control detected no previous entries
bleeding into the next scan. Race/builds still unfinished; sealed
patch not yet published.
