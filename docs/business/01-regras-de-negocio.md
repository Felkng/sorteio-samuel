# 01 — Regras de Negócio (`sorteio_samuel`)

Este documento consolida todas as regras de negócio da plataforma **Sorteio Samuel**, servindo como fonte única de verdade para o desenvolvimento incremental pós-POC.

---

## Catálogo de Regras de Negócio

### RN-01 — Landing Page Institucional (`/`)
- A página inicial (`/`) apresenta a **história do Samuel** através de blocos de conteúdo compostos por **textos, imagens e vídeos**.
- **Mídia externa**: Por decisão arquitetural desta versão, imagens e vídeos são referenciados por **links externos** (ex: YouTube, Vimeo, URLs públicas de imagem), evitando sobrecarga de armazenamento no servidor.
- Deve existir um botão de chamada principal (CTA) que redireciona diretamente para `/sorteios`.
- Todo o conteúdo da Landing Page é dinâmico e gerenciável pelo Administrador.

---

### RN-02 — Listagem e Ciclo de Vida dos Sorteios (`/sorteios`)
- A rota `/sorteios` lista os **sorteios atuais (ativos)** e os **sorteios que já ocorreram (encerrados/sorteados)**.
- **Estados possíveis de um sorteio**:
  - `draft` (Rascunho): visível apenas para o Administrador; não aparece para participantes.
  - `active` (Ativo): aberto para participação e compras.
  - `closed` (Encerrado): prazo finalizado ou encerrado manualmente pelo Admin; **não aceita novas compras**, apenas visualização.
  - `drawn` (Sorteado): sorteio encerrado com número(s) vencedor(es) já apurado(s) e registrado(s).
- Sorteios nos estados `closed` ou `drawn` permanecem visíveis para transparência, mas bloqueados para participação.

---

### RN-03 — Modalidades de Faixa de Rifas (Fixa vs. Ilimitada)
Ao criar um sorteio, o Administrador define o modo de numeração:
1. **Faixa Fixa (`fixed`)**:
   - O Admin define o número inicial e o número final (ex: `1` a `500`).
   - O participante visualiza a grade e pode selecionar **um ou mais números específicos simultaneamente** para pagar em um único PIX.
2. **Faixa Ilimitada (`unlimited`)**:
   - A quantidade total de rifas cresce dinamicamente de acordo com a demanda de participantes, sem teto pré-definido.
   - O participante escolhe apenas a **quantidade de cotas** que deseja comprar e realiza o pagamento do valor total.
   - O sistema gera e atribui **automaticamente** os próximos números disponíveis de forma sequencial e exclusiva dentro de uma transação ACID.

---

### RN-04 — Autenticação Obrigatória Antes do Pagamento
- Visitantes anônimos podem visualizar a Landing Page (`/`) e navegar pelos sorteios (`/sorteios` e detalhes).
- **Para gerar o QR Code PIX**, o usuário **deve estar autenticado**.
- **Dados obrigatórios no cadastro**:
  - Nome completo
  - **CPF** (validado e único no sistema)
  - **WhatsApp** (com DDD)
  - **E-mail** (validado e único no sistema)
  - **Senha** (armazenada com hash seguro `bcrypt`)
- **Login**: O usuário pode autenticar-se informando **E-mail ou CPF** + **Senha**.

---

### RN-05 — Compra Múltipla, Exclusividade e Reserva Temporária (TTL 3 min)
- Um usuário pode comprar **1 ou mais rifas** no mesmo pedido (`order`), gerando um único QR Code PIX com o **valor total** (`quantidade × preço_da_cota`).
- Assim que o checkout é iniciado, todos os números do pedido são reservados atomicamente em transação com status `pending` e validade (**TTL**) de **3 minutos**.
- **Exclusividade absoluta**: Números em estado `pending` (dentro do TTL) ou `paid` não podem ser selecionados nem comprados por mais ninguém.
- Se o pagamento não for confirmado em até 3 minutos, a reserva expira automaticamente e os números retornam ao estado `available`.
- Após confirmação do pagamento via Webhook do Mercado Pago (ou consulta oficial `GET /v1/payments/{id}`), os números mudam definitivamente para `paid`.

---

### RN-06 — Comprovante Individual com Autenticidade Criptográfica (HMAC-SHA256) e QR Code
- Para **cada rifa (número) comprada e paga**, o sistema emite um **comprovante individual**.
- Cada comprovante possui:
  - Dados do sorteio (título, ID), número da rifa, dados do comprador (nome, CPF mascarado/identificador), data/hora da confirmação e ID da transação.
  - **Código de Autenticidade (Hash HMAC-SHA256)**: calculado no servidor a partir de uma chave secreta (`RECEIPT_HMAC_SECRET`) + payload canônico (`raffle_id|number|user_id|order_id|paid_at`), impedindo adulteração ou emissão fraudulenta.
  - **QR Code embutido no comprovante**: codifica o hash/URL de validação para leitura rápida.

---

### RN-07 — Validação de Comprovantes pelo Administrador (com Câmera)
- O Administrador possui uma ferramenta de validação de comprovantes onde pode:
  - **Escanear o QR Code usando a câmera** do celular ou computador diretamente pelo navegador (solicitando permissão via `MediaDevices API` / `getUserMedia`); ou
  - Digitar/colar o código hash manualmente.
- O sistema recalcula/verifica o hash no banco de dados e informa claramente se o comprovante é **Válido (Autêntico)** (exibindo titular, sorteio, número e data) ou **Inválido / Fraudulento**.

---

### RN-08 — Perfil do Participante
- O participante autenticado pode acessar `/perfil` para:
  - Editar suas informações pessoais (nome, WhatsApp, e-mail) e alterar sua senha.
  - Visualizar todos os sorteios em que está participando (ativos e encerrados).
  - Acessar, visualizar e baixar/compartilhar os **comprovantes individuais** (com QR Code e hash) de cada rifa adquirida.

---

### RN-09 — Venda Física / Baixa Manual de Rifas pelo Administrador
- Como alguns números podem ser vendidos fisicamente fora da plataforma, o Administrador pode **reservar/encerrar manualmente** um ou mais números em um sorteio ativo (marcando origem como `physical` / `manual`).
- O Administrador informa os dados do comprador (ou vincula a um usuário cadastrado), registra o pagamento como confirmado e o sistema **gera automaticamente o comprovante oficial com HMAC-SHA256 e QR Code** para ser compartilhado com o comprador (inclusive via WhatsApp).

---

### RN-10 — Encerramento e Apuração do Sorteio (Interno ou Físico)
- O Administrador pode encerrar um sorteio a qualquer momento e realizar a apuração do vencedor por dois meios:
  1. **Sorteio pelo Sistema (`system_random`)**: O backend seleciona aleatoriamente um número vencedor utilizando gerador criptograficamente seguro (`crypto/rand`), considerando **exclusivamente números com status `paid`**.
  2. **Sorteio Físico / Externo (`physical_external`)**: O Administrador realiza o sorteio no mundo real (ex: globo físico, Loteria Federal) e informa o número sorteado no sistema, que valida o titular daquela cota e registra a auditoria da apuração.

---

### RN-11 — Dashboard Administrativo, Gestão de Sorteios e Usuários
- O painel administrativo (`/admin`) oferece:
  - **Lucratividade e Métricas**: Total arrecadado (online vs. físico), quantidade de números vendidos, pendentes e disponíveis, lista de participantes e estimativa líquida.
  - **Gestão de Sorteios**: Criar e editar sorteios (título, descrição, preço da cota, data de início, data de encerramento, faixa fixa/ilimitada e metadados extensíveis).
  - **Gestão da Landing Page (CMS)**: Adicionar, editar, reordenar e remover blocos de texto, imagens (URL) e vídeos (URL) da história do Samuel.
  - **Gestão de Usuários**: Listar, buscar, editar dados de participantes e iniciar contato via WhatsApp.
  - **Perfil do Administrador**: Gerenciar informações pessoais do Admin, com foco em **alteração segura de senha**.

---

### RN-12 — Integração com WhatsApp via Evolution API
- O Administrador pode conectar sua conta de WhatsApp no painel administrativo utilizando a **Evolution API** (escaneando o QR Code de pareamento da instância WhatsApp).
- **Envio Automático de Comprovantes**: Quando a instância da Evolution API estiver conectada e autenticada, toda compra confirmada (seja via Webhook PIX do Mercado Pago ou venda física registrada pelo Admin) dispara automaticamente o envio do(s) comprovante(s) para o **WhatsApp do comprador**.
- **Contato Direto**: O Administrador também pode enviar mensagens/contatar participantes diretamente via WhatsApp a partir da gestão de usuários/participantes.
- Se a sessão do WhatsApp estiver desconectada, a confirmação da compra **nunca deve falhar** — o envio fica registrado como pendente/falho para reenvio posterior, mantendo a compra garantida.
