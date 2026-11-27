# 04 — Arquitetura, Design System & Roadmap Incremental (`sorteio_samuel`)

---

## 1. Design System (Material UI — MUI)

Toda a interface gráfica utilizará **React + Material UI (MUI)** com componentes reutilizáveis e desacoplados para facilitar substituição e manutenção.

### Paleta de Cores Oficial
Configurada centralmente em `frontend/src/theme/theme.js`:

| Papel Semântico | Token MUI | Hexadecimal | Uso Principal |
| :--- | :--- | :--- | :--- |
| **Principal** | `palette.primary.main` | `#75B880` | Botões primários, AppBar, números pagos/confirmados, destaques positivos |
| **Secundária** | `palette.secondary.main` | `#FFD6D6` | Fundos suaves, badges secundários, destaques acolhedores na história do Samuel |
| **Aviso (Warning)** | `palette.warning.main` | `#E6DE06` | Números reservados/pendentes (TTL 3 min), alertas de atenção, cronômetro |
| **Perigo (Danger)** | `palette.error.main` | `#F71400` | Erros de validação, comprovante inválido, reserva expirada, ações destrutivas |
| **Informação (Info)** | `palette.info.main` | `#878CCF` | Sorteios encerrados, badges informativos, links/cards institucionais |

### Organização Desacoplada do Frontend (`frontend/src/`)
```text
frontend/src/
├── theme/                  # Tema global MUI (paleta oficial, tipografia, overrides)
├── services/               # Clientes HTTP isolados (api.js, authService.js, raffleService.js, adminService.js)
├── contexts/               # AuthContext (JWT, user, role)
├── components/
│   ├── common/             # Componentes 100% reutilizáveis (StatusBadge, ConfirmDialog, QrScanner, ReceiptCard)
│   └── layout/             # PublicLayout (Navbar/Footer) e AdminLayout (Sidebar/Drawer)
└── pages/
    ├── public/             # LandingPage (/), RafflesListPage (/sorteios), RaffleDetailPage (/sorteios/:id)
    ├── auth/               # LoginPage, RegisterPage
    ├── user/               # ProfilePage (/perfil)
    └── admin/              # Dashboard, RafflesManager, LandingCMS, UsersManager, WhatsappConnect, ReceiptValidator, AdminProfile
```

---

## 2. Modelagem de Dados Alvo (Portável SQLite -> PostgreSQL)

Mantendo o **Repository Pattern** em Go, o schema evoluirá para suportar multi-sorteios, usuários, pedidos com múltiplos números, comprovantes assinados e CMS:

```mermaid
erDiagram
    USERS {
        string id PK "UUID"
        string name
        string cpf UK "Apenas dígitos, único"
        string email UK "Único"
        string whatsapp
        string password_hash "bcrypt"
        string role "user | admin"
        datetime created_at
        datetime updated_at
    }

    LANDING_BLOCKS {
        string id PK "UUID"
        string type "text | image | video"
        string title
        text content "Texto ou URL externa"
        int display_order
        boolean active
        datetime updated_at
    }

    RAFFLES {
        string id PK "UUID"
        string title
        text description
        string cover_image_url "Link externo"
        decimal ticket_price "Ex: 1.00"
        string range_mode "fixed | unlimited"
        int range_start "Ex: 1"
        int range_end "NULL se unlimited"
        int last_allocated_number "Usado no modo unlimited"
        string status "draft | active | closed | drawn"
        datetime starts_at
        datetime ends_at
        int winner_number "NULL até apuração"
        string draw_method "system_random | physical_external"
        string draw_notes
        datetime drawn_at
        text metadata_json "Campos extensíveis futuros"
        datetime created_at
    }

    ORDERS {
        string id PK "UUID"
        string raffle_id FK
        string user_id FK
        decimal total_amount
        int quantity
        string origin "online_pix | physical_manual"
        string mp_payment_id "ID no Mercado Pago"
        string qr_code
        text qr_code_base64
        string status "pending | paid | expired | cancelled"
        datetime created_at
        datetime expires_at "created_at + 3 min"
        datetime paid_at
    }

    TICKETS {
        string id PK "UUID"
        string raffle_id FK
        int number "UNIQUE(raffle_id, number)"
        string order_id FK
        string user_id FK
        string status "pending | paid"
        datetime updated_at
    }

    RECEIPTS {
        string id PK "UUID"
        string ticket_id FK
        string raffle_id FK
        string order_id FK
        string user_id FK
        int number
        string auth_hash UK "HMAC-SHA256 hex"
        string whatsapp_status "not_sent | sent | failed"
        datetime issued_at
    }

    USERS ||--o{ ORDERS : "realiza"
    RAFFLES ||--o{ ORDERS : "recebe"
    ORDERS ||--o{ TICKETS : "contem 1..N"
    TICKETS ||--o| RECEIPTS : "gera comprovante"
```

---

## 3. Mecanismo de Autenticidade dos Comprovantes (Anti-fraude)

Para garantir que nenhuma rifa ou comprovante possa ser falsificado:
1. **Assinatura Criptográfica**:
   - Variável de ambiente `RECEIPT_HMAC_SECRET` no servidor (nunca exposta).
   - Payload canônico: `fmt.Sprintf("%s|%d|%s|%s|%d", raffleID, number, userID, orderID, paidAt.Unix())`.
   - `auth_hash = hex(HMAC_SHA256(RECEIPT_HMAC_SECRET, payload))`.
2. **QR Code no Comprovante**:
   - Embutido visualmente no componente `ReceiptCard`, contendo o `auth_hash` (ou URL `/admin/validar?hash=<auth_hash>`).
3. **Validação com Câmera no Painel Admin**:
   - Componente desacoplado `QrScanner` utilizando `html5-qrcode` (baseado na API nativa `navigator.mediaDevices.getUserMedia`).
   - Ao abrir a câmera, o navegador pede permissão ao Admin; ao ler o QR Code, consulta `GET /api/admin/receipts/validate/:hash`, que valida a existência no banco **e** recalcula o HMAC para confirmar integridade.

---

## 4. Integração com Evolution API (WhatsApp)

- **Configuração via `.env`**:
  - `EVOLUTION_API_URL` (ex: `http://evolution-api:8080` ou URL externa)
  - `EVOLUTION_API_KEY`
  - `EVOLUTION_INSTANCE_NAME` (ex: `sorteio_samuel`)
- **Fluxo**:
  - Backend atua como proxy seguro para a Evolution API (sem expor a API Key no frontend):
    - `GET /api/admin/whatsapp/status` -> verifica se a instância está `open` (conectada).
    - `GET /api/admin/whatsapp/qrcode` -> obtém o QR Code Base64 de pareamento para o Admin escanear.
    - `POST /api/admin/whatsapp/send` -> envia mensagem direta a um participante.
  - **Disparo Automático**: Serviço `ReceiptNotifier` em goroutine após confirmação de pagamento envia mensagem formatada no WhatsApp do comprador contendo número(s) comprado(s), hash de autenticidade e imagem/link do comprovante.

---

## 5. Roadmap de Desenvolvimento Incremental (6 Fases)

Cada fase abaixo é uma entrega completa, testável e com commits atômicos:

| Fase | Escopo Principal | Entregáveis Chave |
| :--- | :--- | :--- |
| **Fase 1** | **Design System MUI + Roteamento + Landing Page + `/sorteios`** | Tema MUI com a paleta oficial (`#75B880`, `#FFD6D6`, `#E6DE06`, `#F71400`, `#878CCF`), componentes reutilizáveis, React Router (`/` Landing Page da história do Samuel com mídias externas, `/sorteios` listando ativos e encerrados). |
| **Fase 2** | **Autenticação (E-mail/CPF + Senha) & Perfil do Usuário** | Tabela `users`, cadastro com validação de CPF, login JWT (aceitando E-mail ou CPF), middleware RBAC (`user`/`admin`), seed do primeiro Admin via `.env`, página `/perfil` para edição de dados e senha. |
| **Fase 3** | **Multi-Sorteios, Compra Múltipla, Faixa Ilimitada & Comprovantes SHA** | Tabelas `raffles`, `orders`, `tickets`, `receipts`; seleção múltipla (faixa fixa) e compra por quantidade com geração automática (faixa ilimitada); PIX consolidado com TTL de 3 min; emissão de comprovante individual com HMAC-SHA256 + QR Code exibido no `/perfil`. |
| **Fase 4** | **Painel Admin — Sorteios, Venda Física, Lucratividade, Apuração & Validador Câmera** | Dashboard financeiro (lucratividade, participantes), CRUD de sorteios, baixa manual de venda física gerando comprovante oficial, encerramento e apuração (`crypto/rand` ou físico), leitor de QR Code com câmera para validar comprovantes. |
| **Fase 5** | **Painel Admin — CMS da Landing Page, Gestão de Usuários & Perfil Admin** | Editor CRUD de blocos (texto, link de imagem, link de vídeo) da história do Samuel, tela de gestão de usuários e tela de perfil/alteração de senha do Admin. |
| **Fase 6** | **Integração Evolution API (WhatsApp)** | Conexão via QR Code no painel Admin, envio automático de comprovante para o WhatsApp do comprador após compra confirmada e botão de contato direto com participantes. |
