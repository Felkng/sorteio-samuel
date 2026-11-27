# 03 — Casos de Uso (`sorteio_samuel`)

## Atores do Sistema
- **Visitante**: Pessoa não autenticada que acessa a Landing Page e visualiza sorteios.
- **Participante (`user`)**: Usuário autenticado com CPF, WhatsApp, e-mail, nome e senha.
- **Administrador (`admin`)**: Gestor da plataforma com acesso total ao painel `/admin`.
- **Mercado Pago (Ator Externo)**: Processador de pagamentos PIX e emissor de Webhooks.
- **Evolution API (Ator Externo)**: Gateway de mensageria WhatsApp conectado à sessão do Administrador.

---

## Mapa Geral de Casos de Uso

```mermaid
flowchart LR
    Visitante["Visitante"] --> UC01["UC-01: Ver Landing Page"]
    Visitante --> UC02["UC-02: Listar Sorteios"]
    Visitante --> UC03["UC-03: Cadastrar / Login"]

    Participante["Participante"] --> UC04A["UC-04A: Comprar Números (Faixa Fixa)"]
    Participante --> UC04B["UC-04B: Comprar Cotas (Faixa Ilimitada)"]
    Participante --> UC06["UC-06: Perfil & Comprovantes"]

    Admin["Administrador"] --> UC07["UC-07: Gerenciar Landing Page (CMS)"]
    Admin --> UC08["UC-08: Gerenciar Sorteios"]
    Admin --> UC09["UC-09: Registrar Venda Física"]
    Admin --> UC10["UC-10: Dashboard & Lucratividade"]
    Admin --> UC11["UC-11: Encerrar & Apurar Sorteio"]
    Admin --> UC12["UC-12: Gerenciar Usuários & WhatsApp"]
    Admin --> UC13["UC-13: Conectar Evolution API"]
    Admin --> UC14["UC-14: Validar Comprovante (Câmera)"]
    Admin --> UC15["UC-15: Perfil & Senha Admin"]
```

---

## Especificação dos Casos de Uso

### UC-01 — Visualizar Landing Page (História do Samuel)
- **Ator**: Visitante / Participante.
- **Fluxo Principal**:
  1. Usuário acessa `/`.
  2. Sistema busca os blocos de conteúdo ativos (textos, links de imagens e links de vídeos) configurados pelo Admin.
  3. Sistema renderiza a página com a identidade visual oficial (`#75B880` / `#FFD6D6`).
  4. Usuário clica no botão **"Ver Sorteios"** e é redirecionado para `/sorteios`.

---

### UC-02 — Visualizar Sorteios Atuais e Encerrados
- **Ator**: Visitante / Participante.
- **Fluxo Principal**:
  1. Usuário acessa `/sorteios`.
  2. Sistema exibe duas seções/abas: **Sorteios Ativos** e **Sorteios Encerrados**.
  3. Ao clicar em um sorteio ativo, abre `/sorteios/:id` permitindo seleção/compra.
  4. Ao clicar em um sorteio encerrado/sorteado, exibe resumo e vencedor (se apurado), com botões de compra desabilitados.

---

### UC-03 — Cadastrar Conta e Fazer Login
- **Ator**: Visitante.
- **Fluxo Principal (Cadastro)**:
  1. Visitante acessa `/cadastro` (ou é direcionado ao tentar gerar PIX sem login).
  2. Informa Nome, CPF, WhatsApp, E-mail e Senha.
  3. Sistema valida formato do CPF, unicidade de CPF/E-mail e gera hash da senha.
  4. Conta criada e sessão JWT iniciada automaticamente, retornando o usuário ao checkout (se veio de lá).
- **Fluxo Principal (Login)**:
  1. Visitante informa **E-mail ou CPF** + **Senha**.
  2. Sistema valida credenciais e retorna JWT + dados do perfil.
- **Fluxos Alternativos**:
  - **FA-01**: CPF inválido ou já cadastrado -> retorna `400`/`409` com mensagem amigável.

---

### UC-04A — Comprar Múltiplos Números (Sorteio de Faixa Fixa)
- **Ator**: Participante.
- **Pré-condição**: Sorteio com status `active` e modo `fixed`.
- **Fluxo Principal**:
  1. Usuário visualiza a grade de números (Disponível, Reservado, Pago).
  2. Seleciona 1 ou mais números disponíveis; barra inferior mostra quantidade selecionada e valor total.
  3. Clica em **"Finalizar e Gerar PIX"**.
  4. Se não estiver logado, sistema abre fluxo de Login/Cadastro (`UC-03`) preservando os números selecionados.
  5. Backend inicia transação ACID, verifica disponibilidade de **todos** os números escolhidos e reserva-os com TTL de 3 minutos.
  6. Backend cria cobrança PIX no Mercado Pago no valor total e retorna QR Code + Copia e Cola + cronômetro regressivo de 3 minutos.
  7. Participante efetua o pagamento; Mercado Pago envia Webhook (e frontend faz polling).
  8. Backend confirma pagamento, efetiva todos os números como `paid`, gera 1 comprovante com HMAC-SHA256 + QR Code para cada número e dispara envio via Evolution API (se conectada).
- **Fluxos Alternativos**:
  - **FA-01 (Conflito de número)**: Se um dos números foi reservado por outro usuário no mesmo instante, a transação sofre rollback (`409 Conflict`) informando qual número ficou indisponível.
  - **FA-02 (Expiração de 3 min)**: Se não pagar em 3 minutos, o pedido expira e todos os números voltam a `available`.

---

### UC-04B — Comprar Cotas Automáticas (Sorteio de Faixa Ilimitada)
- **Ator**: Participante.
- **Pré-condição**: Sorteio com status `active` e modo `unlimited`.
- **Fluxo Principal**:
  1. Usuário seleciona a **quantidade de cotas** (ex: 1, 5, 10 ou valor digitado) e visualiza o valor total.
  2. Clica em **"Comprar Cotas"** (autenticando-se via `UC-03` caso não esteja logado).
  3. Backend inicia transação ACID, aloca automaticamente os próximos `N` números sequenciais disponíveis (expandindo o total do sorteio dinamicamente) e os reserva por 3 minutos.
  4. Backend gera QR Code PIX consolidado no Mercado Pago.
  5. Após confirmação do pagamento, os números alocados são efetivados como `paid` e exibidos ao participante com seus respectivos comprovantes individuais (HMAC-SHA256 + QR Code).

---

### UC-05 — Gerar Comprovante Criptográfico (Sistema)
- **Ator**: Sistema (disparado após `UC-04A`, `UC-04B` ou `UC-09`).
- **Fluxo Principal**:
  1. Para cada número efetivado como `paid`, o sistema monta o payload canônico (`raffle_id|number|user_id|order_id|paid_at`).
  2. Calcula `signature = HMAC-SHA256(RECEIPT_HMAC_SECRET, payload)`.
  3. Persiste o registro em `receipts` com código único e gera QR Code contendo a URL/hash de validação.
  4. Se a Evolution API estiver conectada, enfileira/dispara o envio do comprovante para o WhatsApp do comprador.

---

### UC-06 — Gerenciar Perfil e Acessar Comprovantes
- **Ator**: Participante.
- **Fluxo Principal**:
  1. Participante acessa `/perfil`.
  2. Visualiza aba **"Meus Dados"** (edição de nome, e-mail, WhatsApp e alteração de senha).
  3. Visualiza aba **"Meus Sorteios e Comprovantes"** listando cada sorteio participado e os números comprados.
  4. Clica em um número para abrir o cartão visual do comprovante contendo os dados da rifa, o hash SHA e o QR Code, com opção de baixar/imprimir ou compartilhar.

---

### UC-07 — Gerenciar Conteúdo da Landing Page (Admin CMS)
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin/landing`.
  2. Adiciona, edita, reordena ou remove blocos de conteúdo (título, parágrafo de texto, URL de imagem externa, URL de vídeo externo).
  3. Salva alterações; a página `/` reflete o novo conteúdo imediatamente.

---

### UC-08 — Criar e Editar Sorteios
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin/sorteios`.
  2. Cria novo sorteio informando: título, descrição, preço da cota, data de início, data de encerramento, modo (`fixed` com faixa inicial/final ou `unlimited`) e campos extras (ex: prêmio, regulamento, imagem de capa via URL).
  3. Pode editar informações e datas de sorteios existentes a qualquer momento.

---

### UC-09 — Registrar Venda Física / Manual de Números
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa os detalhes de um sorteio ativo em `/admin/sorteios/:id`.
  2. Seleciona um ou mais números livres (ou informa quantidade, se ilimitado) e clica em **"Registrar Venda Física"**.
  3. Seleciona um usuário já cadastrado ou informa os dados do comprador físico (nome, CPF, WhatsApp, e-mail).
  4. Backend reserva e confirma imediatamente os números como `paid` (origem `physical`), gerando os comprovantes individuais com HMAC-SHA256 + QR Code.
  5. Admin visualiza o comprovante gerado para compartilhar (e, se Evolution API estiver ativa, pode/faz o envio automático ao WhatsApp do comprador).

---

### UC-10 — Visualizar Dashboard de Lucratividade e Participantes
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin` (Dashboard).
  2. Visualiza cards e gráficos com: total arrecadado (bruto e líquido estimado), quantidade de vendas online vs. físicas, taxa de ocupação dos sorteios, lista de números escolhidos e tabela pesquisável de participantes.

---

### UC-11 — Encerrar Sorteio e Apurar Vencedor
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin/sorteios/:id` e clica em **"Encerrar Sorteio"**.
  2. Sistema muda o status para `closed` (bloqueando novas compras).
  3. Admin escolhe o modo de apuração:
     - **Sorteio pelo Sistema**: Sistema sorteia aleatoriamente (`crypto/rand`) entre os números `paid` e registra o vencedor + timestamp + auditoria.
     - **Sorteio Físico / Externo**: Admin informa o número sorteado no mundo real e observação (ex: "Loteria Federal concurso X"); sistema valida que o número foi pago, vincula ao participante e registra o vencedor.
  4. Status do sorteio passa para `drawn` e o resultado fica disponível na plataforma.

---

### UC-12 — Gerenciar Usuários e Contatar via WhatsApp
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin/usuarios`.
  2. Pesquisa usuários por nome, CPF, e-mail ou WhatsApp; visualiza histórico de compras de cada um.
  3. Clica em **"Contatar via WhatsApp"** para enviar mensagem direta pela Evolution API (ou abrir link `wa.me` como fallback).

---

### UC-13 — Conectar WhatsApp via Evolution API
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin/whatsapp`.
  2. Sistema consulta o status da instância na Evolution API.
  3. Caso desconectado, exibe o **QR Code de pareamento** da Evolution API na tela.
  4. Admin escaneia com o WhatsApp do celular; status muda para **`Conectado`**.
  5. A partir desse momento, compras confirmadas disparam automaticamente o envio dos comprovantes para o WhatsApp do comprador.

---

### UC-14 — Validar Comprovante com Leitor de QR Code (Câmera)
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin/validar`.
  2. Clica em **"Escanear QR Code com Câmera"**.
  3. Navegador solicita permissão de acesso à câmera do dispositivo (`getUserMedia`).
  4. Admin aponta a câmera para o QR Code do comprovante apresentado pelo participante.
  5. Frontend lê o código/hash e consulta `GET /api/admin/receipts/validate/:hash`.
  6. Backend verifica existência e recomputa a assinatura HMAC-SHA256.
  7. Tela exibe selo verde (`#75B880`) **"Comprovante Autêntico"** com todos os dados oficiais (titular, CPF, sorteio, número, data da compra), ou selo vermelho (`#F71400`) **"Comprovante Inválido / Não Encontrado"**.
- **Fluxo Alternativo**:
  - **FA-01**: Se o dispositivo não tiver câmera ou permissão for negada, o Admin pode digitar/colar o hash manualmente no campo de texto.

---

### UC-15 — Gerenciar Perfil e Senha do Administrador
- **Ator**: Administrador.
- **Fluxo Principal**:
  1. Admin acessa `/admin/perfil`.
  2. Edita dados pessoais (nome, e-mail, WhatsApp) ou altera sua senha informando senha atual + nova senha + confirmação.
  3. Sistema valida senha atual, atualiza o hash `bcrypt` no banco e confirma a operação.
