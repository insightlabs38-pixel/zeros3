# MA2027 / MA2030: query the file’s actual disk descriptor
Leaf benchmark with ext4, three directory depths, six rotated rounds:
0 extra levels 729 ns path / 292 ns held descriptor; 24 levels
1,543 / 301 ns. Same filesystem identity; leaf timing is not a
whole cache measurement. MA2030 invokes the held descriptor route
for each write's actual disk-space check, falling back to the
existing path check if the descriptor is unavailable.
