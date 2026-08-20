# ExportStream v2

ExportStream v2 is a local-first export and restore orchestrator. The public package builds deterministic JSONL plans, frames byte-bounded chunks, verifies sequence integrity, resumes partial writes from checkpoints, finalizes sinks, and reports retry schedules. The internal runtime connects snapshots, leases, journals, verification receipts, retry workers, restore cursors, manifests, retention policy, audit chains, metrics, and an HTTP catalog endpoint.

Run `go run -mod=vendor ./cmd/export-demo` for the complete in-memory export. Run `go test -mod=vendor -count=1 ./...`, `go build -mod=vendor ./...`, and `go vet -mod=vendor ./...` for the public regression gates.
