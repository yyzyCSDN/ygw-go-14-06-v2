# Export Stream container

Build for amd64:

```bash
./build_benzhi_docker.sh export-stream:amd64 linux/amd64
```

Build for arm64:

```bash
./build_benzhi_docker.sh export-stream:arm64 linux/arm64
```

Inside the container run:

```bash
go build ./...
go test ./...
go vet ./...
go run ./cmd/export-demo
```
