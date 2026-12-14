# MA3302: Retain Verify's original process-side no-stub guard

MA3300 eliminates dormant client construction and still drains an
existing fill, but reviewing its diff found a wider wait: before
the change, Verify does not wait when the process has no registered
stubs. Keep that outer guard and use lookup-only inside it. Treat
the broader MA3300 patch as experimental even if its suite passes.
Exercise configured-but-no-stubs with a held existing fill, plus
a genuinely offloaded peer with its preexisting fill held. Seal
only this narrower version, with authenticated inverse and builds.
