BINARY := tools-ssg
OUT := dist

.PHONY: build test run clean preview

build:
	go build -o $(BINARY) ./cmd/ssg

test:
	go test ./...

# Offline build: local widgets only, no Linkding credentials needed.
run: build
	./$(BINARY) --offline --tools-dir tools --out-dir $(OUT) --verbose

preview: run
	cd $(OUT) && python3 -m http.server 8787

clean:
	rm -rf $(OUT) $(BINARY)

lint:
	gofmt -l . && go vet ./...
