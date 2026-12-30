# Lossless scale=1 compatibility control

The primary NASA tiled compression convention declares both scale0 and scale1 lossless, so the initial scale0-only candidate had an avoidable compatibility restriction. Independently generate three actual CFITSIO64 wire tiles (unsigned8 odd, signed16 extrema, signed32 extrema odd), 54 raw pixels, exact decoder inverse and external coefficient magnitude. The scale1 wires match corresponding scale0 outputs byte-for-byte except the 4-byte scale field; exact external output replay0. Native should accept 0/1, refuse true lossy scale>1.
