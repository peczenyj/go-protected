.PHONY: info fmt goimports gofumpt lint tidy go_fix go_vet golangci test coverage clean

info:
	go version

fmt: goimports gofumpt
	$(info === format done)

goimports:
	goimports -e -l -w -local github.com/peczenyj/go-protected .

gofumpt:
	gofumpt -l -w -extra .

lint: tidy go_fix go_vet golangci
	$(info === lint done)

tidy:
	go mod tidy
	go mod verify

go_fix:
	go fix ./...

go_vet:
	go vet -all ./...

golangci:
	docker run -t --rm -v $(PWD):/app -w /app golangci/golangci-lint:latest  golangci-lint run -v

test:
	go test -v ./...

coverage:
	go test -v -race -cover -covermode=atomic -coverprofile coverage.out ./...

clean:
	rm -f $(BINARY)
	rm -f coverage.*
	rm -f .test_report.xml
