.PHONY: build install uninstall

# Put nest on your PATH via Go's bin dir (usually ~/go/bin).
# Ensure that directory is on PATH, then run: make install

build:
	go build -o nest ./cmd/nest

install:
	go install ./cmd/nest

uninstall:
	rm -f "$$(go env GOPATH)/bin/nest"
