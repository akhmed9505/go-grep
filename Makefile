BINARY=go-grep
BIN_DIR=bin
TEST_SCRIPT=./integration/test_e2e.sh

.PHONY: build test lint run integration clean

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) ./cmd/go-grep

test: build
	go test -v ./...
	@chmod +x $(TEST_SCRIPT)
	bash $(TEST_SCRIPT)

integration: build
	@chmod +x $(TEST_SCRIPT)
	bash $(TEST_SCRIPT)

run: build
	./$(BIN_DIR)/$(BINARY) $(or $(ARGS),"Target" testdata/sample.txt)

lint:
	go vet ./...

clean:
	rm -rf $(BIN_DIR)
	rm -rf ./integration/test_results
	rm -f ref*.txt out*.txt diff.log
