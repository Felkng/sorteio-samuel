# Referência de DDL, Migrations e Histórico de Alterações (`sorteio_samuel`)

Este documento centraliza a **governança do banco de dados**, o **dicionário de dados vigente** e o **histórico cronológico (Changelog)** de todas as modificações no DDL da plataforma.

---

## 1. Política de Gerenciamento de DDL (Migrations)

1. **DDL gerenciado exclusivamente via Migrations**:
   - Nenhuma alteração estrutural (criação/alteração/remoção de tabelas, colunas, constraints ou índices) deve ser escrita inline em código Go.
   - Todas as alterações devem residir em `internal/database/migrations/` como pares de arquivos SQL numerados sequencialmente:
     - `NNNN_descricao_curta.up.sql` (aplica a alteração)
     - `NNNN_descricao_curta.down.sql` (reverte a alteração)
2. **Imutabilidade de Migrations Aplicadas**:
   - Nunca altere uma migration que já foi commitada/aplicada em ambiente de desenvolvimento compartilhado ou produção. Para ajustes, crie uma nova migration sequencial (`NNNN+1`).
3. **Portabilidade SQLite -> PostgreSQL**:
   - Utilize SQL padrão ANSI compatível tanto com SQLite quanto com PostgreSQL (`VARCHAR`, `INTEGER`, `TEXT`, `DECIMAL(10,2)`, `TIMESTAMP`, `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT EXISTS`).
4. **Sincronização Obrigatória (Regra do Projeto)**:
   - Sempre que uma nova migration for criada, é **obrigatório** atualizar no mesmo commit:
     - [docs/database/DER.md](DER.md) (Seção 1 — DER Atual)
     - Este documento (`docs/database/DDL-REFERENCE.md`): atualizar o **Dicionário de Dados** e adicionar uma nova entrada no **Changelog de Alterações de DDL** com a **data (`YYYY-MM-DD`)** e **o que foi modificado**.

---

## 2. Dicionário de Dados Atual

### Tabela `schema_migrations`
Controla automaticamente quais migrations SQL já foram aplicadas no banco.

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `version` | `VARCHAR(255)` | `PRIMARY KEY` | Nome do arquivo/versão da migration aplicada (ex: `0001_initial_poc_schema`). |
| `applied_at` | `TIMESTAMP` | `NOT NULL` | Data/hora em UTC em que a migration foi executada. |

---

### Tabela `tickets`
Tabela mestra dos números do sorteio (estado atual da POC).

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `number` | `INTEGER` | `PRIMARY KEY` | Número do bilhete no sorteio (1 a 100 na POC). |
| `status` | `VARCHAR(20)` | `NOT NULL`, `DEFAULT 'available'` | Estado atual do número (`available`, `pending`, `paid`). |
| `current_reservation_id` | `VARCHAR(64)` | `NULL` | Referência lógica à reserva ativa em `ticket_reservations(id)`. |
| `updated_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC da última alteração de estado. |

---

### Tabela `ticket_reservations`
Histórico e auditoria de todas as operações de reserva de números (incluindo expiradas e pagas).

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `id` | `VARCHAR(64)` | `PRIMARY KEY` | UUID v4 único da operação de reserva. |
| `number` | `INTEGER` | `NOT NULL` | Número escolhido na reserva. |
| `buyer_email` | `VARCHAR(255)` | `NOT NULL` | E-mail informado pelo participante. |
| `buyer_whatsapp` | `VARCHAR(30)` | `NOT NULL` | WhatsApp informado pelo participante. |
| `amount` | `DECIMAL(10,2)` | `NOT NULL` | Valor da reserva em BRL (ex: `1.00`). |
| `transaction_id` | `VARCHAR(100)` | `NULL` | ID do pagamento retornado pela API do Mercado Pago. |
| `external_reference` | `VARCHAR(100)` | `NOT NULL` | Referência externa enviada ao Mercado Pago (`raffle_number_X`). |
| `qr_code` | `TEXT` | `NULL` | Código PIX Copia e Cola (EMV). |
| `qr_code_base64` | `TEXT` | `NULL` | Imagem PNG do QR Code PIX codificada em Base64. |
| `ticket_url` | `TEXT` | `NULL` | Link do comprovante/ticket no Mercado Pago. |
| `status` | `VARCHAR(20)` | `NOT NULL` | Estado da reserva (`pending`, `paid`, `expired`, `cancelled`). |
| `created_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC da criação da reserva. |
| `expires_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC limite de expiração (`created_at + 3 minutos`). |
| `paid_at` | `TIMESTAMP` | `NULL` | Data/hora UTC da confirmação do pagamento. |

**Índices em `ticket_reservations`:**
- `idx_res_number` (`number`)
- `idx_res_txid` (`transaction_id`)
- `idx_res_extref` (`external_reference`)
- `idx_res_status_expires` (`status`, `expires_at`)

---

### Tabela `landing_blocks`
Armazena os blocos dinâmicos de conteúdo (textos, links externos de imagens e vídeos) exibidos na Landing Page (`/`) sobre a história do Samuel.

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `id` | `VARCHAR(64)` | `PRIMARY KEY` | Identificador único (UUID ou slug) do bloco. |
| `type` | `VARCHAR(20)` | `NOT NULL` | Tipo de mídia/conteúdo (`text`, `image`, `video`). |
| `title` | `VARCHAR(255)` | `NOT NULL`, `DEFAULT ''` | Título opcional exibido acima do bloco. |
| `content` | `TEXT` | `NOT NULL` | Texto do parágrafo ou URL externa de imagem/vídeo. |
| `display_order` | `INTEGER` | `NOT NULL`, `DEFAULT 0` | Ordem crescente de renderização na página inicial. |
| `active` | `BOOLEAN` | `NOT NULL`, `DEFAULT 1` | Indica se o bloco está publicado (`1`) ou oculto (`0`). |
| `updated_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC da última edição. |

**Índices em `landing_blocks`:**
- `idx_landing_active_order` (`active`, `display_order`)

---

### Tabela `raffles`
Catálogo de sorteios da plataforma (ativos, rascunhos, encerrados e sorteados), suportando faixa fixa e faixa ilimitada.

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `id` | `VARCHAR(64)` | `PRIMARY KEY` | Identificador único do sorteio. |
| `title` | `VARCHAR(255)` | `NOT NULL` | Título público do sorteio. |
| `description` | `TEXT` | `NOT NULL`, `DEFAULT ''` | Descrição e regulamento resumido. |
| `cover_image_url` | `TEXT` | `NOT NULL`, `DEFAULT ''` | URL externa da imagem de capa. |
| `ticket_price` | `DECIMAL(10,2)` | `NOT NULL`, `DEFAULT 1.00` | Valor unitário de cada cota em BRL. |
| `range_mode` | `VARCHAR(20)` | `NOT NULL`, `DEFAULT 'fixed'` | Modo de numeração (`fixed` ou `unlimited`). |
| `range_start` | `INTEGER` | `NOT NULL`, `DEFAULT 1` | Número inicial da faixa. |
| `range_end` | `INTEGER` | `NULL` | Número final da faixa (`NULL` quando `range_mode = 'unlimited'`). |
| `last_allocated_number` | `INTEGER` | `NOT NULL`, `DEFAULT 0` | Último número gerado automaticamente no modo ilimitado. |
| `status` | `VARCHAR(20)` | `NOT NULL`, `DEFAULT 'draft'` | Estado atual (`draft`, `active`, `closed`, `drawn`). |
| `starts_at` | `TIMESTAMP` | `NULL` | Data/hora prevista de início. |
| `ends_at` | `TIMESTAMP` | `NULL` | Data/hora prevista de encerramento. |
| `winner_number` | `INTEGER` | `NULL` | Número vencedor apurado (quando `drawn`). |
| `draw_method` | `VARCHAR(30)` | `NULL` | Método da apuração (`system_random` ou `physical_external`). |
| `draw_notes` | `TEXT` | `NOT NULL`, `DEFAULT ''` | Notas de auditoria da apuração. |
| `drawn_at` | `TIMESTAMP` | `NULL` | Data/hora da apuração. |
| `metadata_json` | `TEXT` | `NOT NULL`, `DEFAULT '{}'` | Metadados extensíveis em JSON. |
| `created_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC de criação do registro. |

**Índices em `raffles`:**
- `idx_raffles_status_created` (`status`, `created_at`)

---

### Tabela `users`
Armazena as contas de participantes (`user`) e administradores (`admin`) da plataforma.

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `id` | `VARCHAR(64)` | `PRIMARY KEY` | UUID v4 único do usuário. |
| `name` | `VARCHAR(255)` | `NOT NULL` | Nome completo do usuário. |
| `cpf` | `VARCHAR(11)` | `NOT NULL`, `UNIQUE` | CPF contendo apenas os 11 dígitos validados. |
| `email` | `VARCHAR(255)` | `NOT NULL`, `UNIQUE` | E-mail normalizado em letras minúsculas. |
| `whatsapp` | `VARCHAR(30)` | `NOT NULL` | Telefone/WhatsApp com DDD. |
| `password_hash` | `VARCHAR(255)` | `NOT NULL` | Hash seguro da senha gerado via `bcrypt`. |
| `role` | `VARCHAR(20)` | `NOT NULL`, `DEFAULT 'user'` | Papel de acesso (`user` ou `admin`). |
| `created_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC do cadastro. |
| `updated_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC da última atualização de perfil/senha. |

**Índices em `users`:**
- `idx_users_cpf` (`cpf`)
- `idx_users_email` (`email`)

---

### Tabela `orders`
Pedidos consolidados de compra de 1 ou mais rifas em um sorteio específico (gerando 1 único QR Code PIX unificado).

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `id` | `VARCHAR(64)` | `PRIMARY KEY` | UUID v4 único do pedido. |
| `raffle_id` | `VARCHAR(64)` | `NOT NULL` | Referência ao sorteio (`raffles.id`). |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | Referência ao usuário comprador (`users.id`). |
| `total_amount` | `DECIMAL(10,2)` | `NOT NULL` | Valor total do pedido (`quantity * ticket_price`). |
| `quantity` | `INTEGER` | `NOT NULL` | Quantidade de números incluídos no pedido. |
| `origin` | `VARCHAR(30)` | `NOT NULL`, `DEFAULT 'online_pix'` | Origem da venda (`online_pix` ou `physical_manual`). |
| `mp_payment_id` | `VARCHAR(100)` | `NULL` | ID do pagamento gerado na API do Mercado Pago. |
| `qr_code` | `TEXT` | `NULL` | Código PIX Copia e Cola unificado. |
| `qr_code_base64` | `TEXT` | `NULL` | Imagem Base64 do QR Code PIX unificado. |
| `ticket_url` | `TEXT` | `NULL` | Link do ticket no Mercado Pago. |
| `status` | `VARCHAR(20)` | `NOT NULL`, `DEFAULT 'pending'` | Estado do pedido (`pending`, `paid`, `expired`, `cancelled`). |
| `created_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC de criação. |
| `expires_at` | `TIMESTAMP` | `NOT NULL` | Data/hora limite da reserva (`created_at + 3 minutos`). |
| `paid_at` | `TIMESTAMP` | `NULL` | Data/hora UTC da confirmação do pagamento. |

---

### Tabela `raffle_tickets`
Bilhetes individuais reservados ou pagos por sorteio, com unicidade garantida por `(raffle_id, number)`.

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `id` | `VARCHAR(64)` | `PRIMARY KEY` | UUID v4 do bilhete. |
| `raffle_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE(raffle_id, number)` | Sorteio ao qual o número pertence. |
| `number` | `INTEGER` | `NOT NULL`, `UNIQUE(raffle_id, number)` | Número da rifa dentro do sorteio. |
| `order_id` | `VARCHAR(64)` | `NOT NULL` | Pedido consolidado (`orders.id`). |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | Titular do bilhete (`users.id`). |
| `status` | `VARCHAR(20)` | `NOT NULL`, `DEFAULT 'pending'` | Estado do bilhete (`pending` ou `paid`). |
| `updated_at` | `TIMESTAMP` | `NOT NULL` | Data/hora da última atualização. |

---

### Tabela `receipts`
Comprovantes oficiais individuais (1 por rifa paga) assinados criptograficamente com HMAC-SHA256 para validação anti-fraude.

| Coluna | Tipo | Restrições | Descrição |
| :--- | :--- | :--- | :--- |
| `id` | `VARCHAR(64)` | `PRIMARY KEY` | UUID v4 do comprovante. |
| `ticket_id` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE` | Referência 1:1 ao bilhete (`raffle_tickets.id`). |
| `raffle_id` | `VARCHAR(64)` | `NOT NULL` | Sorteio vinculado (`raffles.id`). |
| `order_id` | `VARCHAR(64)` | `NOT NULL` | Pedido vinculado (`orders.id`). |
| `user_id` | `VARCHAR(64)` | `NOT NULL` | Titular do comprovante (`users.id`). |
| `number` | `INTEGER` | `NOT NULL` | Número da rifa comprovada. |
| `auth_hash` | `VARCHAR(128)` | `NOT NULL`, `UNIQUE` | Assinatura hexadecimal HMAC-SHA256 verificável no servidor. |
| `whatsapp_status` | `VARCHAR(20)` | `NOT NULL`, `DEFAULT 'not_sent'` | Status de entrega via Evolution API (`not_sent`, `sent`, `failed`). |
| `issued_at` | `TIMESTAMP` | `NOT NULL` | Data/hora UTC da emissão (alinhada ao `paid_at`). |

---

## 3. Changelog de Alterações de DDL

| Data | Migration | O que foi modificado | Reflexo no DER |
| :--- | :--- | :--- | :--- |
| `2026-11-27` | `0001_initial_poc_schema` | Extração do DDL inline da POC para sistema de migrations versionadas (`embed.FS` + tabela `schema_migrations`). Formalização das tabelas `tickets` e `ticket_reservations` com índices `idx_res_number`, `idx_res_txid`, `idx_res_extref` e `idx_res_status_expires`. | Criada Seção 1 (DER Atual) com `SCHEMA_MIGRATIONS`, `TICKETS` e `TICKET_RESERVATIONS`, e Seção 2 (DER Alvo) para evolução incremental. |
| `2026-11-27` | `0002_landing_and_raffles_catalog` | Criação das tabelas `landing_blocks` (com índice `idx_landing_active_order`) e `raffles` (com índice `idx_raffles_status_created`) para suportar a Landing Page da história do Samuel e o catálogo de sorteios ativos/encerrados, incluindo seed inicial idempotente. | Promovidas as entidades `LANDING_BLOCKS` e `RAFFLES` para a Seção 1 (DER Atual) em `docs/database/DER.md`. |
| `2026-11-27` | `0003_seed_landing_gallery_photos` | Migration de dados (seed) inserindo 3 blocos adicionais de imagem externa em `landing_blocks` para popular a Grade de Fotos na Landing Page e reordenando o bloco de vídeo. | Sem alteração estrutural no DER. |
| `2026-11-30` | `0004_users_and_auth` | Criação da tabela `users` (com constraints `UNIQUE` em `cpf` e `email`, suporte a `role` `user`/`admin` e índices `idx_users_cpf` e `idx_users_email`) para autenticação JWT (E-mail ou CPF + Senha) e gestão de perfil. | Promovida a entidade `USERS` para a Seção 1 (DER Atual) em `docs/database/DER.md`. |
| `2026-11-30` | `0005_multi_raffle_orders_and_receipts` | Criação das tabelas `orders`, `raffle_tickets` (com `UNIQUE(raffle_id, number)`) e `receipts` (com `auth_hash UNIQUE` para assinatura HMAC-SHA256) + seed do sorteio `raffle-samuel-02` em modo Faixa Ilimitada (`unlimited`). | Promovidas as entidades `ORDERS`, `RAFFLE_TICKETS` e `RECEIPTS` e seus relacionamentos para a Seção 1 (DER Atual) em `docs/database/DER.md`. |
