# Development

Go 1.26+, restic.

```sh
go build ./...
go vet ./...
go test ./... -race
golangci-lint run
docker build -f deploy/Dockerfile -t belaypoint:dev .
```

Development guidelines: [`CLAUDE.md`](../CLAUDE.md). Internals:
[Architecture](architecture.md), [Security model](security.md).

Please report vulnerabilities privately, see [SECURITY.md](../SECURITY.md).
