VERSION?=1.0.0

PUBSUB_EMULATOR_HOST=localhost:8085

DOCKER_IMAGE_BASE= hephaestus
DOCKER_IMAGE_WORKER= $(DOCKER_IMAGE_BASE)-worker
DOCKER_IMAGE_API=$(DOCKER_IMAGE_BASE)-api
DOCKER_COMPOSE_FILE=docker-compose.yml
DOCKER_COMPOSE_CMD = docker compose -f $(DOCKER_COMPOSE_FILE)

DATABASE_URL?=postgres://hephaestus_rw_user:hephaestus@localhost:5432/hephaestus?sslmode=disable
DOCKER_MIGRATE_RUN = docker run --rm -v $(shell pwd)/db/migrations:/migrations --network host migrate/migrate -path=/migrations -database "$(DATABASE_URL)"

#==========Setup=========
.PHONY: install-air
install-air:
	go install github.com/air-verse/air@latest

.PHONY: install
install:
	go mod tidy

.PHONY: check-air
check-air:
	@command -v air >/dev/null 2>&1 || { echo >&2 "air not installed. Run 'make install-air'"; exit 1; }

#=========Dev infrastructure=======
.PHONY: up
up:
	./scripts/setup-dev-infra.sh

.PHONY: down
down:
	./scripts/cleanup-dev-infra.sh

.PHONY: restart-infra
restart-infra: down up

# ========Dev servers (live reloading)======
.PHONY: dev-api
dev-api: check-air
	@echo "Starting API dev server..."
	air -c air.api.toml

.PHONY: dev-worker
dev-worker: check-air
	@echo "Starting Worker dev server..."
	PUBSUB_EMULATOR_HOST=$(PUBSUB_EMULATOR_HOST) air -c air.worker.toml


# ==========Build=============
.PHONY: build-api
build-api:
	@mkdir -p bin
	go build -o bin/api ./cmd/api

.PHONY: build-worker
build-worker:
	@mkdir -p bin
	go build -o bin/worker ./cmd/worker

.PHONY: build-cli
build-cli:
	@mkdir -p bin
	go build -o bin/cli ./cmd/cli
	chmod +x ./bin/cli

.PHONY: build
build: install build-api build-worker build-cli

#=========Test===========
.PHONY: test
test:
	go test -v ./...

#=========Cleanup===========
.PHONY: clean
clean:
	rm -rf bin/ tmp

.PHONY: rebuild
rebuild: clean build

#=========Docker===========
.PHONY: docker-base
docker-base:
	docker build --target base -t $(DOCKER_IMAGE_BASE):$(VERSION) .

.PHONY: docker-build-api
docker-build-api:
	docker build --target api -t $(DOCKER_IMAGE_API):$(VERSION) .

.PHONY: docker-build-worker
docker-build-worker:
	docker build --target worker -t $(DOCKER_IMAGE_WORKER):$(VERSION) .

.PHONY: docker-start-api
docker-start-api: docker-build-api
	docker run --rm --name api-container -p 8080:8080 $(DOCKER_IMAGE_API):$(VERSION)

.PHONY: docker-start-worker
docker-start-worker: docker-build-worker
	docker run --rm --name worker-container $(DOCKER_IMAGE_WORKER):$(VERSION)

.PHONY: docker-stop
docker-stop:
	-docker stop api-container worker-container

.PHONY: docker-rm
docker-rm:
	-docker rm api-container worker-container

.PHONY: docker-clean
docker-clean: docker-stop docker-rm
	-docker rmi $(DOCKER_IMAGE_API):$(VERSION) $(DOCKER_IMAGE_WORKER):$(VERSION) $(DOCKER_IMAGE_BASE):$(VERSION)

#=========Migrations===========
.PHONY: create-migration
create-migration:
	@read -p "Enter migration name: " name; \
	docker run --rm --user $(shell id -u):$(shell id -g) -v $(shell pwd)/db/migrations:/migrations migrate/migrate create -ext sql -dir /migrations $$name

.PHONY: apply-migration
apply-migration:
	$(DOCKER_MIGRATE_RUN) up

.PHONY: rollback-migration
rollback-migration:
	$(DOCKER_MIGRATE_RUN) down 1

.PHONY: force-migration
force-migration:
	@read -p "Enter version to force: " version; \
	$(DOCKER_MIGRATE_RUN) force $$version

#=========Compose Infra===========
.PHONY: compose-up
compose-up:
	$(DOCKER_COMPOSE_CMD) up -d

.PHONY: migrate-up-docker
migrate-up-docker:
	$(DOCKER_COMPOSE_CMD) up migrations

.PHONY: compose-down
compose-down:
	$(DOCKER_COMPOSE_CMD) down