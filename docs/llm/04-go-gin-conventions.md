# 04 — Convenções de Código Go + Gin & Segurança

Este documento define os padrões de arquitetura e implementação que qualquer LLM ou desenvolvedor deve seguir neste repositório.

---

## 1. Estrutura de Diretórios

```text
sorteio_samuel/
├── AGENTS.md                        # Índice rápido para LLMs e Agentes de IA
├── docs/
│   └── llm/                         # Documentação técnica detalhada para LLMs
│       ├── 00-project-overview.md
│       ├── 01-mercadopago-orders-api-pix.md
│       ├── 02-mercadopago-payments-api-pix.md
│       ├── 03-mercadopago-store-and-pos.md
│       └── 04-go-gin-conventions.md
├── internal/
│   ├── mercadopago/
│   │   ├── client.go                # Cliente HTTP autenticado para a API do Mercado Pago
│   │   ├── client_test.go           # Testes unitários do cliente e parsing de payloads
│   │   └── models.go                # Structs de Request/Response (Orders, Payments, Stores, POS, Webhooks)
│   └── raffle/
│       └── store.go                 # Gerenciamento concorrente (thread-safe) dos números do sorteio
├── .env                             # Variáveis de ambiente locais (NÃO COMITAR)
├── .env.example                     # Template das variáveis de ambiente
├── .gitignore
├── go.mod
├── go.sum
├── main.go                          # Entrypoint e configuração de rotas Gin
└── main_test.go                     # Testes de integração das rotas HTTP e Webhook
```

---

## 2. Regras de Ouro para Integração com o Mercado Pago

1. **Segurança de Credenciais (`.env`)**:
   - Carregue o `.env` usando `github.com/joho/godotenv` no `main.go` (sem falhar caso o arquivo não exista em produção, onde as variáveis vêm do ambiente do SO/container).
   - **Jamais** exponha `MP_ACCESS_TOKEN` em respostas HTTP ou logs públicos.
2. **Idempotência (`X-Idempotency-Key`)**:
   - Todo `POST` de criação no Mercado Pago (`/v1/orders`, `/v1/payments`, `/v2/pos`) **deve** incluir o header `X-Idempotency-Key` com um UUID v4 único (`github.com/google/uuid`).
3. **Verificação da Fonte da Verdade no Webhook**:
   - Nunca marque um número do sorteio como `paid` confiando apenas no JSON recebido no `POST /api/webhooks/mercadopago`.
   - Sempre extraia o `data.id` e o `type` (`"order"` ou `"payment"`), faça uma requisição autenticada (`GET /v1/orders/{id}` ou `GET /v1/payments/{id}`) para a API do Mercado Pago e só aprove o número do sorteio se a API confirmar que o status é `"processed"` ou `"approved"`.
4. **Concorrência na Reserva de Números**:
   - Dois usuários não podem escolher o mesmo número ao mesmo tempo. No MVP em memória (`internal/raffle/store.go`), proteja o mapa de números com `sync.RWMutex`. Em banco de dados relacional futuro (PostgreSQL/SQLite), utilize `UNIQUE` constraint ou `SELECT ... FOR UPDATE`.
5. **Transparência de Erros da API do Mercado Pago**:
   - Quando a API do Mercado Pago retornar um status HTTP `>= 400`, preserve o status code e o corpo JSON original de erro do Mercado Pago na resposta da nossa API para facilitar o diagnóstico durante o desenvolvimento.
