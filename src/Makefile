.PHONY: help build up down shell run logs

DOCKER_COMPOSE := docker compose -f ../docker-compose.yml
SERVICE := golang

help:
	@printf "Usage:\n"
	@printf "  make build\tBuild the Docker image using docker-compose\n"
	@printf "  make up\tStart the Docker Compose service in detached mode\n"
	@printf "  make down\tStop and remove Docker Compose services\n"
	@printf "  make shell\tOpen a shell in the running container\n"
	@printf "  make run cmd=...\tRun a command in a temporary container\n"
	@printf "  make logs\tFollow container logs\n"

build:
	$(DOCKER_COMPOSE) build

up:
	$(DOCKER_COMPOSE) up -d

down:
	$(DOCKER_COMPOSE) down

shell:
	$(DOCKER_COMPOSE) exec $(SERVICE) bash

run:
	@if [ -z "$(cmd)" ]; then \
		echo "Usage: make run cmd=\"go run ...\""; \
		exit 1; \
	fi
	$(DOCKER_COMPOSE) run --rm $(SERVICE) sh -lc "$(cmd)"

logs:
	$(DOCKER_COMPOSE) logs -f
