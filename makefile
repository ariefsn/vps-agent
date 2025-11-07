APP_NAME := vps
VERSION ?= 1.0.0
PORT := 8080
BUILD_DIR := build
DIST_DIR := dist
IMAGE_NAME := ariefsn/$(APP_NAME)-agent
PUBLISH ?= false

# ------------------------------
# Helper for conditional run (only used for push)
# ------------------------------
define run
	@echo "👉 $1"
	@if [ "$(PUBLISH)" = "true" ]; then \
		$1; \
	else \
		echo "💡 (dry-run) $1"; \
	fi
endef

# ------------------------------
# Code generation
# ------------------------------
generate.gql:
	go run github.com/99designs/gqlgen generate

# ------------------------------
# Multi-platform build
# ------------------------------
all: clean mac mac-amd windows linux package docker

# macOS (Apple Silicon)
mac:
	@echo "🍏 Building for macOS (arm64)..."
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(APP_NAME)-mac-arm64 -ldflags "-X main.Version=$(VERSION)" .

# macOS (Intel)
mac-amd:
	@echo "🍎 Building for macOS (amd64)..."
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(APP_NAME)-mac-amd64 -ldflags "-X main.Version=$(VERSION)" .

# Windows (64-bit)
windows:
	@echo "🪟 Building for Windows (amd64)..."
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe -ldflags "-X main.Version=$(VERSION)" .

# Linux (64-bit)
linux:
	@echo "🐧 Building for Linux (amd64)..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 -ldflags "-X main.Version=$(VERSION)" .

# ------------------------------
# Packaging
# ------------------------------
package:
	@echo "📦 Packaging all builds..."
	mkdir -p $(DIST_DIR)
	cd $(BUILD_DIR) && \
	zip -q ../$(DIST_DIR)/$(APP_NAME)-windows-amd64-v$(VERSION).zip $(APP_NAME)-windows-amd64.exe && \
	tar -czf ../$(DIST_DIR)/$(APP_NAME)-mac-arm64-v$(VERSION).tar.gz $(APP_NAME)-mac-arm64 && \
	tar -czf ../$(DIST_DIR)/$(APP_NAME)-mac-amd64-v$(VERSION).tar.gz $(APP_NAME)-mac-amd64 && \
	tar -czf ../$(DIST_DIR)/$(APP_NAME)-linux-amd64-v$(VERSION).tar.gz $(APP_NAME)-linux-amd64

# ------------------------------
# Docker build & publish
# ------------------------------
docker:
	@echo "🐳 Building Docker images for $(IMAGE_NAME)..."
	docker buildx build --platform=linux/amd64,linux/arm64 -t $(IMAGE_NAME):$(VERSION) -t $(IMAGE_NAME):latest --push .

docker.push:
	@echo "🚀 Publishing Docker images..."
	$(call run,docker push $(IMAGE_NAME):$(VERSION))
	$(call run,docker push $(IMAGE_NAME):latest)

docker.all: docker docker.push

# ------------------------------
# Cleanup
# ------------------------------
clean:
	@echo "🧹 Cleaning build and dist directories..."
	rm -rf $(BUILD_DIR) $(DIST_DIR)
	mkdir -p $(BUILD_DIR) $(DIST_DIR)

# ------------------------------
# Help
# ------------------------------
help:
	@echo "Available targets:"
	@echo "  make mac              → Build for macOS (arm64)"
	@echo "  make mac-amd          → Build for macOS (amd64)"
	@echo "  make windows          → Build for Windows (amd64)"
	@echo "  make linux            → Build for Linux (amd64)"
	@echo "  make package          → Package all builds"
	@echo "  make docker           → Build Docker image (:version + :latest)"
	@echo "  make docker.push      → Push image ke Docker Hub (dry-run default)"
	@echo "  make docker.all       → Build + Push"
	@echo "  make all              → Build semua platform + Docker"
	@echo ""
	@echo "Flags:"
	@echo "  VERSION=<semver>      → set versi build (default: 1.0.0)"
	@echo "  PUBLISH=true          → jalankan push beneran (default: dry-run)"
	@echo ""
	@echo "Contoh:"
	@echo "  make docker VERSION=1.2.3"
	@echo "  make docker.push VERSION=1.2.3 PUBLISH=true"

kill.port:
	@PID=$$(lsof -ti tcp:$(PORT)); \
	if [ -z "$$PID" ]; then \
		echo "No process found on port $(PORT)"; \
	else \
		echo "Killing process on port $(PORT): PID=$$PID"; \
		kill -9 $$PID; \
	fi