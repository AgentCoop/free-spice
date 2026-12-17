# Manufacturer PSpice compatibility corpus

This corpus contains original, unencrypted manufacturer SPICE netlists for
testing the frontend, HIR, semantic compiler, elaboration and (eventually)
numerical simulation. These files are local test inputs, not free-spice source
code and not a distributable device-model library.

## Restore / verify

From the repository root:

```sh
python3 tests/fixtures/pspice/fetch.py
python3 tests/fixtures/pspice/fetch.py --verify
```

The manifest pins exact TI archive revisions, official download URLs, archive
SHA-256 hashes, extracted netlist hashes, paths and source inventory counts.
No model text is modified. The fetcher refuses checksum changes instead of
silently refreshing a fixture. The original complete ZIP files are retained;
selected netlists and documentation are also extracted under each part's
`original/` directory, preserving relative paths.

## Rights and Git

Vendor models remain subject to the manufacturer's terms and copyright
notices. Unencrypted does not mean open-source or freely redistributable.
The `vendor/` directory is ignored by Git; commit only this documentation,
the manifest, the fetcher, and independently authored tests. Review the
applicable terms before using or redistributing models. The downloader does
not accept any click-through license or bypass protected models.

## Use in tests

Use individual library files for syntax and declaration tests; include
related files when resolving a complete circuit. Vendor-supplied .cir/.net
files may depend on additional installed PSpice libraries or generated
schematic netlists. Archives contain the original supporting files.

Each model is intentionally kept separate: repeated helper subcircuit names
are common across TI libraries. Do not combine all libraries into one
implicit global namespace. The manifest's element counts include X instances
and are lexical inventory counts, not flattened topology counts.

The corpus is not an assertion that the current parser, normalizer or solver
supports every construct. Compatibility tests should record stage-specific
results, and regular unit tests should not require network access. For offline
CI without these optional vendor files, skip corpus tests explicitly.
