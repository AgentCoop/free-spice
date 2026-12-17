# Compatibility policy

PSpice is the primary target; SPICE3 and LTspice are secondary dialects.

Initial priorities: SUBCKT, MODEL, PARAM, FUNC, INCLUDE, LIB, controlled sources, PULSE/PWL/SIN/EXP, VALUE/IF/LIMIT/TABLE, voltage-controlled switches. Next: LAPLACE, delays and digital primitives. Preserve suffix rules, parameter scoping, source locations and dialect-specific evaluation semantics.

A target milestone is running an unmodified, unencrypted manufacturer switching regulator model (e.g. TPS61022) with comparable reference waveforms. No such model is included or claimed supported yet. Respect upstream model and simulator licenses; keep proprietary fixtures out of source control unless redistribution is permitted.

Record simulator version, model checksum, analysis options, tolerances, waveform alignment and comparison metrics in each compatibility fixture.
