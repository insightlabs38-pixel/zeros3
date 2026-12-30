# Public external miniSEED decoder acquisition

Pin official EarthScope pymseed 1.1.0 (bundled libmseed) and separate simplemseed 1.0.2 external validation wheels by official PyPI SHA-256. The native candidate does not use either as a runtime dependency. Initial reference uses pymseed's record reader with unpack_data and validate_crc enabled plus official source JSON. simplemseed is available for a second independent validation where useful.
