# DER — Diagrama Entidade-Relacionamento (`sorteio_samuel`)

> **Governança:** Este arquivo deve ser atualizado **obrigatoriamente** sempre que uma nova migration alterar a estrutura do banco de dados (DDL). Consulte o histórico detalhado e o dicionário de dados em [DDL-REFERENCE.md](DDL-REFERENCE.md).

---

## 1. DER Atual (Sincronizado com as Migrations Aplicadas)

**Última migration refletida:** `0005_multi_raffle_orders_and_receipts` (`2026-11-30`)

```mermaid
erDiagram
    SCHEMA_MIGRATIONS {
        varchar version PK "Nome/versão da migration aplicada"
        timestamp applied_at "Data/hora UTC da aplicação"
    }

    USERS {
        varchar id PK "UUID do usuário"
        varchar name "Nome completo"
        varchar cpf UK "11 dígitos, único (idx_users_cpf)"
        varchar email UK "E-mail normalizado, único (idx_users_email)"
        varchar whatsapp "WhatsApp com DDD"
        varchar password_hash "Hash bcrypt da senha"
        varchar role "user | admin"
        timestamp created_at "Data/hora de criação"
        timestamp updated_at "Última atualização"
    }

    LANDING_BLOCKS {
        varchar id PK "UUID ou slug do bloco"
        varchar type "text | image | video"
        varchar title "Título do bloco"
        text content "Texto ou URL externa de imagem/vídeo"
        int display_order "Ordem de exibição na Landing Page"
        boolean active "Se está visível em /"
        timestamp updated_at "Última atualização"
    }

    RAFFLES {
        varchar id PK "UUID ou slug do sorteio"
        varchar title "Título do sorteio"
        text description "Descrição detalhada"
        text cover_image_url "URL externa da imagem de capa"
        decimal ticket_price "Preço unitário da cota"
        varchar range_mode "fixed | unlimited"
        int range_start "Número inicial da faixa"
        int range_end "Número final (NULL se unlimited)"
        int last_allocated_number "Último número gerado no modo unlimited"
        varchar status "draft | active | closed | drawn"
        timestamp starts_at "Data/hora de início"
        timestamp ends_at "Data/hora de encerramento"
        int winner_number "Número sorteado (NULL até apuração)"
        varchar draw_method "system_random | physical_external"
        text draw_notes "Observações da apuração"
        timestamp drawn_at "Data/hora da apuração"
        text metadata_json "Campos extensíveis em JSON"
        timestamp created_at "Data/hora de criação"
    }

    TICKETS {
        int number PK "Número do sorteio (1 a 100 na POC)"
        varchar status "available | pending | paid"
        varchar current_reservation_id FK "ID da reserva ativa (NULL se livre)"
        timestamp updated_at "Última atualização"
    }

    TICKET_RESERVATIONS {
        varchar id PK "UUID da operação de reserva"
        int number "Número escolhido (idx_res_number)"
        varchar buyer_email "E-mail do comprador"
        varchar buyer_whatsapp "WhatsApp do comprador"
        decimal amount "Valor da cota (1.00)"
        varchar transaction_id "ID da transação Mercado Pago (idx_res_txid)"
        varchar external_reference "raffle_number_X (idx_res_extref)"
        text qr_code "PIX Copia e Cola"
        text qr_code_base64 "Imagem PNG do QR Code em Base64"
        text ticket_url "URL do ticket Mercado Pago"
        varchar status "pending | paid | expired | cancelled"
        timestamp created_at "Data/hora da reserva"
        timestamp expires_at "Data/hora limite (+3 minutos)"
        timestamp paid_at "Data/hora da confirmação (NULL se não pago)"
    }

    ORDERS {
        varchar id PK "UUID do pedido consolidado"
        varchar raffle_id FK "Sorteio vinculado"
        varchar user_id FK "Comprador autenticado"
        decimal total_amount "Valor total (quantity * ticket_price)"
        int quantity "Quantidade de rifas no pedido"
        varchar origin "online_pix | physical_manual"
        varchar mp_payment_id "ID do pagamento no Mercado Pago"
        text qr_code "PIX Copia e Cola unificado"
        text qr_code_base64 "QR Code PIX Base64 unificado"
        text ticket_url "URL do ticket Mercado Pago"
        varchar status "pending | paid | expired | cancelled"
        timestamp created_at "Data/hora de criação"
        timestamp expires_at "Limite de expiração (+3 minutos)"
        timestamp paid_at "Data/hora da confirmação"
    }

    RAFFLE_TICKETS {
        varchar id PK "UUID do bilhete"
        varchar raffle_id FK "UNIQUE(raffle_id, number)"
        int number "Número da rifa neste sorteio"
        varchar order_id FK "Pedido vinculado"
        varchar user_id FK "Titular do bilhete"
        varchar status "pending | paid"
        timestamp updated_at "Última atualização"
    }

    RECEIPTS {
        varchar id PK "UUID do comprovante"
        varchar ticket_id FK "UK - 1 comprovante por bilhete"
        varchar raffle_id FK "Sorteio vinculado"
        varchar order_id FK "Pedido vinculado"
        varchar user_id FK "Titular da rifa"
        int number "Número da rifa"
        varchar auth_hash UK "Assinatura HMAC-SHA256 hex"
        varchar whatsapp_status "not_sent | sent | failed"
        timestamp issued_at "Data/hora da emissão"
    }

    TICKETS ||--o| TICKET_RESERVATIONS : "current_reservation_id (legado POC)"
    USERS ||--o{ ORDERS : "realiza"
    RAFFLES ||--o{ ORDERS : "recebe"
    ORDERS ||--o{ RAFFLE_TICKETS : "contem 1..N"
    RAFFLE_TICKETS ||--o| RECEIPTS : "emite comprovante"
```

---

## 2. DER Alvo (Arquitetura Completa pós-POC — Referência para Próximas Migrations)

> **Nota:** As entidades abaixo representam o modelo completo planejado no Roadmap Incremental ([docs/business/04-arquitetura-e-roadmap-incremental.md](../business/04-arquitetura-e-roadmap-incremental.md)). À medida que cada migration (`0002`, `0003`, ...) for implementada, as tabelas correspondentes serão promovidas para a **Seção 1 (DER Atual)**.

```mermaid
erDiagram
    USERS {
        varchar id PK "UUID"
        varchar name
        varchar cpf UK "Apenas dígitos, único"
        varchar email UK "Único"
        varchar whatsapp
        varchar password_hash "bcrypt"
        varchar role "user | admin"
        timestamp created_at
        timestamp updated_at
    }

    LANDING_BLOCKS {
        varchar id PK "UUID"
        varchar type "text | image | video"
        varchar title
        text content "Texto ou URL externa"
        int display_order
        boolean active
        timestamp updated_at
    }

    RAFFLES {
        varchar id PK "UUID"
        varchar title
        text description
        varchar cover_image_url "Link externo"
        decimal ticket_price
        varchar range_mode "fixed | unlimited"
        int range_start
        int range_end "NULL se unlimited"
        int last_allocated_number
        varchar status "draft | active | closed | drawn"
        timestamp starts_at
        timestamp ends_at
        int winner_number "NULL até apuração"
        varchar draw_method "system_random | physical_external"
        varchar draw_notes
        timestamp drawn_at
        text metadata_json "Campos extensíveis"
        timestamp created_at
    }

    ORDERS {
        varchar id PK "UUID"
        varchar raffle_id FK
        varchar user_id FK
        decimal total_amount
        int quantity
        varchar origin "online_pix | physical_manual"
        varchar mp_payment_id
        text qr_code
        text qr_code_base64
        varchar status "pending | paid | expired | cancelled"
        timestamp created_at
        timestamp expires_at
        timestamp paid_at
    }

    TICKETS {
        varchar id PK "UUID"
        varchar raffle_id FK
        int number "UNIQUE(raffle_id, number)"
        varchar order_id FK
        varchar user_id FK
        varchar status "pending | paid"
        timestamp updated_at
    }

    RECEIPTS {
        varchar id PK "UUID"
        varchar ticket_id FK
        varchar raffle_id FK
        varchar order_id FK
        varchar user_id FK
        int number
        varchar auth_hash UK "HMAC-SHA256 hex"
        varchar whatsapp_status "not_sent | sent | failed"
        timestamp issued_at
    }

    USERS ||--o{ ORDERS : "realiza"
    RAFFLES ||--o{ ORDERS : "recebe"
    ORDERS ||--o{ TICKETS : "contem 1..N"
    TICKETS ||--o| RECEIPTS : "gera comprovante"
```
