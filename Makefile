.PHONY: test
test:
	go test ./...

.PHONY: go-check
go-check:
	go vet ./...
	go test -race -coverprofile=go-coverage.out ./...
	go tool cover -func=go-coverage.out
	go tool cover -func=go-coverage.out | awk '/^total:/ {found=1; if ($$3+0 < 100) exit 1} END {if (!found) exit 1}'
