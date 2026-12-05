.PHONY: test
test:
	bash -n git-suggest-version
	python3 -m unittest discover -s tests -v

.PHONY: go-check
go-check:
	go vet ./...
	go test -race -coverprofile=go-coverage.out ./...
	go tool cover -func=go-coverage.out
	go tool cover -func=go-coverage.out | awk '/^total:/ {found=1; if ($$3+0 < 100) exit 1} END {if (!found) exit 1}'
