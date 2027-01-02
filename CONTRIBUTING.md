# Contributing to godevtool

Thanks for helping with godevtool.

## Before you start

- Check the open issues and pull requests so that you do not duplicate work.
- For a new package or a change to a public API, open an issue first and describe the proposed design.
- Keep each pull request focused on one change.

## Set up

You need Go 1.21 or newer. The toolkit has zero external dependencies, so please do not add one without discussing it first.

```bash
go test ./...
```

## Make your change

- Follow the existing package layout. Each feature lives in its own package.
- Add or update tests for behaviour you change.
- Update the README and the relevant page under `docs/` when a public API, option or dashboard feature changes.
- Keep the dashboard and examples working with the change.

## Before you open a pull request

Format, vet and test the whole module:

```bash
gofmt -w .
go vet ./...
go test ./...
```

In the pull request, explain what changed, why, and how you tested it.
