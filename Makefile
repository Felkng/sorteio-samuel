.PHONY: help up down build build-frontend build-backend test test-backend test-frontend logs logs-backend logs-frontend restart clean dev-backend tunnel front_end back_end

# Variáveis
DOCKER_COMPOSE = docker compose
NGROK_DOMAIN = cleora-noncongratulatory-effortfully.ngrok-free.dev

help: ## Exibe este menu de ajuda com os comandos disponíveis
	@echo "Comandos disponíveis no Makefile:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

up: ## Sobe os containers da aplicação em background (docker compose up -d)
	$(DOCKER_COMPOSE) up -d

down: ## Para e remove os containers (docker compose down)
	$(DOCKER_COMPOSE) down

build: ## Constrói as imagens dos containers (ou use: make build front_end / make build back_end)
ifeq ($(filter front_end,$(MAKECMDGOALS)),front_end)
	$(DOCKER_COMPOSE) build frontend
else ifeq ($(filter back_end,$(MAKECMDGOALS)),back_end)
	$(DOCKER_COMPOSE) build backend
else
	$(DOCKER_COMPOSE) build $(filter-out $@,$(MAKECMDGOALS))
endif

build-frontend: ## Constrói apenas o container do frontend
	$(DOCKER_COMPOSE) build frontend

build-backend: ## Constrói apenas o container do backend
	$(DOCKER_COMPOSE) build backend

front_end:
	@:

back_end:
	@:

restart: down up ## Reinicia todos os containers

logs: ## Acompanha os logs de todos os containers em tempo real (docker compose logs -f)
	$(DOCKER_COMPOSE) logs -f

logs-backend: ## Acompanha apenas os logs do backend
	$(DOCKER_COMPOSE) logs -f backend

logs-frontend: ## Acompanha apenas os logs do frontend
	$(DOCKER_COMPOSE) logs -f frontend

test: test-backend test-frontend ## Executa todos os testes automatizados (Backend Go + Frontend Vitest)

test-backend: ## Executa todos os testes automatizados do backend em Go
	go test -v ./...

test-frontend: ## Executa todos os testes automatizados do frontend React (Vitest via Docker)
	$(DOCKER_COMPOSE) run --rm frontend npm test

dev-backend: ## Executa o backend diretamente no host sem Docker (go run main.go)
	go run main.go

tunnel: ## Inicia o túnel ngrok apontando para a porta 8080 do backend
	ngrok http 8080 --url https://$(NGROK_DOMAIN)

clean: ## Limpa binários e arquivos temporários de compilação
	rm -f server main
