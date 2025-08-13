BINARY_NAME=server
BUILD_DIR=bin
ENV=development

.PHONY: all test build run clean
all: test build

test:
	go test ./test/...
build: clean
	@echo ">>> Building binary..."
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/server
run: all
	@echo ">>> Running application"
	APP_ENV=$(ENV) $(BUILD_DIR)/$(BINARY_NAME) --env $(ENV)
clean:
	rm -rf $(BUILD_DIR)