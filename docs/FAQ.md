# Frequently asked questions

## What is godevtool?

godevtool is a developer debugging toolkit for Go. It brings together structured logging, variable inspection, profiling, HTTP monitoring and a real time web dashboard, with no external dependencies.

## How do I add it to a project?

Add the module to your Go project and follow the README examples for the package you need, such as `log`, `inspect`, `profiler` or `httptrace`. Start with one package so you can see its output before enabling the dashboard or middleware.

## What if the dashboard does not load?

Confirm the dashboard is enabled in your options, check the address and port in the startup log, and make sure no other process is using that port. If you run in a container, publish the port and bind to an address reachable from your browser.

## What if HTTP monitoring shows no requests?

Check that the middleware wraps the handler that actually serves traffic, then make a local request and look for it in the trace output. Proxies and health checks can add noise, so note the path and status code you expected to see.

## Should I enable it in production?

Treat the dashboard and inspection features as development tools unless your deployment has reviewed access control, data exposure and performance overhead. Do not expose debugging endpoints to the public internet.

## How do I run the tests and examples?

Run the Go test command from the repository root for the package you changed. The `examples` folder shows focused usage patterns, and `bench` contains benchmark material.

## What should a bug report include?

Include your Go version, operating system, the package involved, a small reproduction, expected behaviour, actual behaviour and the relevant log output with secrets removed.
