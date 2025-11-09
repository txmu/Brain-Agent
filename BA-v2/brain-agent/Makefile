# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
BINARY_NAME=brain-agent

# Build the binary for the current operating system and architecture
# This is the primary target for compiling the code.
build:
	@echo "--- Building Brain Agent ---"
	$(GOBUILD) -o $(BINARY_NAME) .

# Run the application (assumes the binary has been built already)
# This target is now independent of the build process.
run:
	@echo "--- Starting Brain Agent (ensure config.yaml exists) ---"
	./$(BINARY_NAME)

# Clean up build artifacts
clean:
	@echo "--- Cleaning up artifacts ---"
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-linux-amd64
	rm -f $(BINARY_NAME)-linux-arm64
	rm -f $(BINARY_NAME)-windows-amd64.exe

# Cross-compile for Linux (amd64), typical for PVE
build-linux-amd64:
	@echo "--- Building for Linux (amd64) ---"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-linux-amd64 .

# Cross-compile for Linux (arm64), typical for devices like Raspberry Pi or RK3568
build-linux-arm64:
	@echo "--- Building for Linux (arm64) ---"
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GOBUILD) -o $(BINARY_NAME)-linux-arm64 .

# Cross-compile for Windows (amd64)
build-windows-amd64:
	@echo "--- Building for Windows (amd64) ---"
	CGO_ENABLED=0 GOOS=windows GOARCH=amd
