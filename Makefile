BINARY_NAME=go-loadtest
BUILD_DIR=./build
CMD_PATH=./cmd/loadtest

.PHONY: build test bench lint clean run

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)

test:
	go test ./... -v -race -count=1

bench:
	go test ./... -bench=. -benchmem -run=^$$ -count=3

lint:
	go vet ./...

clean:
	rm -rf $(BUILD_DIR) report.html

run: build
	$(BUILD_DIR)/$(BINARY_NAME) $(ARGS)
