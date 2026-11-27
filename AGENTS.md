conversa AGI: agy --conversation=c0bab1af-d2d2-4fed-a4e3-afe1a3810a7e

# AGENTS.md — Contexto para LLMs e Agentes de IA (`sorteio_samuel`)

Este repositório contém o backend em **Go (Golang)** com **Gin Web Framework** para uma aplicação web de **Sorteio Online** integrada ao **Mercado Pago via PIX (QR Code Dinâmico + Confirmação por Webhook)**.

---

## Mapa da Documentação para LLMs (`docs/llm/` e `docs/business/`)

Sempre consulte os arquivos abaixo antes de modificar ou expandir o projeto:

### Regras de Negócio, Requisitos e Roadmap (`docs/business/`)
1. [docs/business/01-regras-de-negocio.md](docs/business/01-regras-de-negocio.md)
   - Catálogo oficial das regras de negócio (`RN-01` a `RN-12`): Landing Page (história do Samuel com links externos), multi-sorteios (faixa fixa e faixa ilimitada automática), autenticação (CPF ou E-mail + Senha), comprovantes individuais com HMAC-SHA256 + QR Code, validação por câmera, venda física, apuração e Evolution API.
2. [docs/business/02-requisitos-funcionais-e-nao-funcionais.md](docs/business/02-requisitos-funcionais-e-nao-funcionais.md)
   - Requisitos Funcionais (`RF-01` a `RF-26`) e Não-Funcionais (`RNF-01` a `RNF-08`), incluindo o Design System MUI.
3. [docs/business/03-casos-de-uso.md](docs/business/03-casos-de-uso.md)
   - Casos de uso detalhados (`UC-01` a `UC-15`) com fluxos principais e alternativos.
4. [docs/business/04-arquitetura-e-roadmap-incremental.md](docs/business/04-arquitetura-e-roadmap-incremental.md)
   - Paleta de cores oficial MUI (`#75B880`, `#FFD6D6`, `#E6DE06`, `#F71400`, `#878CCF`), modelagem ER completa e Roadmap Incremental em 6 Fases.

### Banco de Dados, DER e Governança de DDL (`docs/database/`)
1. [docs/database/DER.md](docs/database/DER.md)
   - Diagrama Entidade-Relacionamento (DER) oficial em Mermaid (DER Atual sincronizado com migrations + DER Alvo da plataforma completa).
2. [docs/database/DDL-REFERENCE.md](docs/database/DDL-REFERENCE.md)
   - Documento de referência do DDL, política de migrations, dicionário de dados e **Changelog cronológico** de todas as alterações estruturais do banco.

> **REGRA OBRIGATÓRIA DE ALTERAÇÃO DE DDL (Para LLMs e Desenvolvedores):**
> - Todo e qualquer ajuste no DDL (criação, alteração ou remoção de tabelas, colunas, constraints ou índices) **DEVE ser gerenciado exclusivamente através de migrations versionadas** em `internal/database/migrations/` (`NNNN_descricao.up.sql` e `NNNN_descricao.down.sql`). Nunca escreva DDL inline no código Go nem edite migrations já aplicadas.
> - **Sempre que houver qualquer alteração no DDL**, é obrigatório refletir o ajuste imediatamente:
>   1. No diagrama em [docs/database/DER.md](docs/database/DER.md);
>   2. No documento de referência [docs/database/DDL-REFERENCE.md](docs/database/DDL-REFERENCE.md), atualizando o dicionário de dados e registrando no **Changelog** a **data da alteração (`YYYY-MM-DD`)**, o nome da migration e **o que foi modificado**.

### Referência Técnica e Integrações (`docs/llm/`)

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
- `POST /api/payments/pix` — **(Payments API `/v1/payments`)** Reserva um número do sorteio por R$ 1,00 (exige email e whatsapp) e gera QR Code PIX dinâmico.
- `GET /api/payments/:id` — Consulta status de um Payment diretamente na API do Mercado Pago e atualiza o número do sorteio se aprovado.
- `POST /api/webhooks/mercadopago` — Recebe Webhooks do Mercado Pago, valida o status real na API oficial e efetiva o número do sorteio como `paid`.
- `POST /api/stores` — Cria uma Loja (`Store`) no Mercado Pago (`POST /users/{USER_ID}/stores`).
- `POST /api/pos` — Cria um Caixa (`POS`) vinculado a uma Loja no Mercado Pago (`POST /v2/pos`).

---

## Comandos Rápidos (Makefile & Docker Compose)

```bash
# Subir aplicação completa (frontend na :3000 e backend na :8080)
make up

# Construir / reconstruir containers
make build

# Acompanhar logs em tempo real
make logs

# Executar testes automatizados
make test

# Parar containers
make down

# Ver todos os comandos disponíveis
make help
```
