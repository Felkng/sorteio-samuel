conversa AGI: agy --conversation=c0bab1af-d2d2-4fed-a4e3-afe1a3810a7e

# AGENTS.md — Contexto para LLMs e Agentes de IA (`sorteio_samuel`)

Este repositório contém o backend em **Go (Golang)** com **Gin Web Framework** para uma aplicação web de **Sorteio Online** integrada ao **Mercado Pago via PIX (QR Code Dinâmico + Confirmação por Webhook)**.

---

## Mapa da Documentação para LLMs (`docs/llm/`)

Sempre consulte os arquivos abaixo dentro de `docs/llm/` antes de modificar ou expandir o projeto:

1. [docs/llm/00-project-overview.md](docs/llm/00-project-overview.md)
   - Regras de negócio do Sorteio Online, ciclo de vida dos números (`available` -> `pending` -> `paid`) e comparação técnica entre as APIs do Mercado Pago (**Checkout Transparente Orders API**, **Checkout Transparente Payments API**, **Checkout Bricks**, **Checkout Pro** e **QR Code Presencial Stores/POS**).
2. [docs/llm/01-mercadopago-orders-api-pix.md](docs/llm/01-mercadopago-orders-api-pix.md)
   - **(Recomendada pelo Mercado Pago para novas integrações)** Especificação completa da **Orders API (`POST /v1/orders` e `GET /v1/orders/{id}`)** no Checkout Transparente para geração de QR Code PIX dinâmico (`qr_code` e `qr_code_base64`) e Webhooks do tópico `order`.
3. [docs/llm/02-mercadopago-payments-api-pix.md](docs/llm/02-mercadopago-payments-api-pix.md)
   - Especificação completa da **Payments API (`POST /v1/payments` e `GET /v1/payments/{id}`)** no Checkout Transparente com `payment_method_id: "pix"`, `notification_url` por requisição e Webhooks do tópico `payment`.
4. [docs/llm/03-mercadopago-store-and-pos.md](docs/llm/03-mercadopago-store-and-pos.md)
   - Referência da API de **Pagamentos Presenciais (In-Person QR Code)**: criação de Loja (`POST /users/{USER_ID}/stores`) e Caixa/POS (`POST /v2/pos`).
5. [docs/llm/04-go-gin-conventions.md](docs/llm/04-go-gin-conventions.md)
   - Arquitetura de código Go + Gin, variáveis de ambiente (`.env`), tratamento de idempotência (`X-Idempotency-Key`) e segurança na validação de Webhooks.

---

## Variáveis de Ambiente (`.env`)

| Variável | Obrigatória | Descrição |
| :--- | :--- | :--- |
| `PORT` | Não (default `8080`) | Porta HTTP do servidor Gin. |
| `MP_ACCESS_TOKEN` | **Sim** | Token privado do Mercado Pago (`APP_USR-...` de teste ou produção). Nunca expor no frontend. |
| `MP_USER_ID` | Condicional | `user_id` numérico da conta Mercado Pago (obrigatório apenas para o endpoint de criação de Loja física `/users/{USER_ID}/stores`). |
| `MP_WEBHOOK_URL` | Opcional | URL pública HTTPS (ex: via `ngrok` ou domínio real) para receber notificações de webhook em `POST /api/webhooks/mercadopago`. |

---

## Endpoints Disponíveis no MVP

- `GET /health` — Status do servidor e verificação das variáveis do `.env`.
- `GET /api/numbers` — Lista os números do sorteio escolhidos e seus status (`pending`, `paid`).
- `POST /api/orders/pix` — **(Orders API `/v1/orders`)** Reserva um número do sorteio e gera QR Code PIX dinâmico.
- `GET /api/orders/:id` — Consulta status de uma Order diretamente na API do Mercado Pago e atualiza o número do sorteio se aprovado.
- `POST /api/payments/pix` — **(Payments API `/v1/payments`)** Reserva um número do sorteio e gera QR Code PIX dinâmico.
- `GET /api/payments/:id` — Consulta status de um Payment diretamente na API do Mercado Pago e atualiza o número do sorteio se aprovado.
- `POST /api/webhooks/mercadopago` — Recebe Webhooks do Mercado Pago (`order` ou `payment`), valida o status real na API do Mercado Pago e efetiva o número do sorteio como `paid`.
- `POST /api/stores` — Cria uma Loja (`Store`) no Mercado Pago (`POST /users/{USER_ID}/stores`).
- `POST /api/pos` — Cria um Caixa (`POS`) vinculado a uma Loja no Mercado Pago (`POST /v2/pos`).

---

## Comandos Rápidos

```bash
# Instalar dependências e atualizar go.sum
go mod tidy

# Executar servidor em modo de desenvolvimento
go run main.go

# Executar testes automatizados
go test -v ./...
```
