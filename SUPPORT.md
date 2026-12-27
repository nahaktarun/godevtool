# Support

Start with the README, the guides in `docs`, and the programs in `examples`. They cover the dashboard, structured logging, inspection, profiling, HTTP tracing, and the other packages.

## Reporting a problem

Search existing issues before opening a new one. A useful report includes:

- the godevtool version or commit and your Go version
- your operating system and architecture
- the package or feature involved, such as `dashboard`, `log`, `inspect`, or `profiler`
- the relevant options passed to `godevtool.Init` or the package constructor
- a small program or handler that reproduces the problem
- the log, dashboard, or error output you saw, and what you expected

If the dashboard does not start or a panel stays empty, mention the address you opened, whether the port was already in use, and any browser console errors.

## Protect private data

Debug output can contain request headers, environment values, database queries, file paths, and inspected variables. Remove credentials, tokens, personal data, and private hostnames from logs, screenshots, profiles, and exports before posting them.

## Feature requests

Open an issue describing the debugging workflow, the package it belongs in, and a small example of the API or output you would like.
