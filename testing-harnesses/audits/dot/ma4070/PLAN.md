# MA4070: build each uncompressed frame program once

MA4018 attributes 64–74 MB to appending literal data while dividing
frames. Stock materializes the growing program before frame boundaries
and dictionary planning are established. Track its identical encoded
length through the existing split decisions; retain literal offsets;
materialize the program into exact capacity at frame close using the
same operations. Compare against the independent stock program, same
planner and holdout, both residual settings, normal and race. Do not
compose MA4068 or alter the wire, dictionaries or threshold.
