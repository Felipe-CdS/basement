GIT_SHA := $(shell git rev-parse --short HEAD)
GIT_TAG := $(shell git describe --tags --abbrev=0)
BUILD_TIME := $(shell date -Iseconds -u)

.PHONY: push
push: build
	docker push coutito/basement:$(GIT_SHA)

.PHONY: build
build:
	docker buildx build \
	--no-cache \
	-t coutito/basement:latest \
	--platform linux/amd64,linux/arm64 \
	--build-arg GIT_TAG=$(GIT_TAG) \
	--build-arg GIT_SHA=$(GIT_SHA) \
	--build-arg BUILD_TIME=$(BUILD_TIME) \
	-t coutito/basement:$(GIT_SHA) .

.PHONY: run
run: create-network
	docker run --rm -p 3000:3000 \
		-v .env:/app/.env \
		--name basement \
		--network depot_network \
		coutito/basement:$(GIT_SHA)

.PHONY: dev
dev: create-network
	GIT_TAG=$(GIT_TAG) GIT_SHA=$(GIT_SHA) BUILD_TIME=$(BUILD_TIME) docker compose up -d 
	docker logs -f basement-container

.PHONY: create-network
create-network:
	docker network inspect depot_network >/dev/null 2>&1 || \
		docker network create depot_network
