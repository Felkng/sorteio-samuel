.PHONY: help up down build test logs logs-backend logs-frontend restart clean dev-backend tunnel

# Variáveis
DOCKER_COMPOSE = docker compose
NGROK_DOMAIN = cleora-noncongratulatory-effortfully.ngrok-free.dev

help: ## Exibe este menu de ajuda com os comandos disponíveis
	@echo "Comandos disponíveis no Makefile:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

up: ## Sobe os containers da aplicação em background (docker compose up -d)
	$(DOCKER_COMPOSE) up -d

down: ## Para e remove os containers (docker compose down)
	$(DOCKER_COMPOSE) down

build: ## Constrói ou reconstrói as imagens dos containers (docker compose build)
	$(DOCKER_COMPOSE) build

restart: down up ## Reinicia todos os containers

logs: ## Acompanha os logs de todos os containers em tempo real (docker compose logs -f)
	$(DOCKER_COMPOSE) logs -f

logs-backend: ## Acompanha apenas os logs do backend
	$(DOCKER_COMPOSE) logs -f backend

logs-frontend: ## Acompanha apenas os logs do frontend
	$(DOCKER_COMPOSE) logs -f frontend

test: ## Executa todos os testes automatizados do backend em Go (go test -v ./...)
	go test -v ./...

dev-backend: ## Executa o backend diretamente no host sem Docker (go run main.go)
	go run main.go

tunnel: ## Inicia o túnel ngrok apontando para a porta 8080 do backend
	ngrok http 8080 --url https://$(NGROK_DOMAIN)

clean: ## Limpa binários e arquivos temporários de compilação
	rm -f server main
