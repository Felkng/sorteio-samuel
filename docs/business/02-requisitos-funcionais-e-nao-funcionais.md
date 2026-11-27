# 02 — Requisitos Funcionais e Não-Funcionais (`sorteio_samuel`)

## 1. Requisitos Funcionais (RF)

### Módulo A — Landing Page e Área Pública
| ID | Requisito | Descrição |
| :--- | :--- | :--- |
| **RF-01** | Exibir Landing Page (`/`) | Renderizar a história do Samuel com blocos de textos, imagens (via link externo) e vídeos incorporados (via link externo). |
| **RF-02** | Navegação para Sorteios | Exibir botão CTA em destaque na Landing Page redirecionando para `/sorteios`. |
| **RF-03** | Listar Sorteios (`/sorteios`) | Exibir separadamente sorteios **atuais (ativos)** e sorteios **já ocorridos (encerrados/sorteados)**. Bloquear compra em sorteios encerrados/sorteados. |

---

### Módulo B — Autenticação e Perfil do Participante
| ID | Requisito | Descrição |
| :--- | :--- | :--- |
| **RF-04** | Cadastro de Participante | Permitir cadastro informando Nome, CPF (com validação de dígitos verificadores), WhatsApp, E-mail e Senha. Impedir duplicidade de CPF ou E-mail. |
| **RF-05** | Login por E-mail ou CPF | Autenticar usuário aceitando **E-mail ou CPF** + **Senha**, emitindo token JWT com expiração e papel (`user` ou `admin`). |
| **RF-06** | Visualizar e Editar Perfil | Permitir ao participante logado editar nome, e-mail, WhatsApp e alterar sua própria senha (exigindo senha atual). |
| **RF-07** | Histórico de Participações | Exibir no perfil todos os sorteios em que o usuário possui rifas reservadas ou pagas, com status atualizado. |
| **RF-08** | Visualizar Comprovantes | Permitir ao usuário acessar, visualizar (com QR Code e hash SHA) e baixar/compartilhar o comprovante de cada rifa comprada. |

---

### Módulo C — Compra de Rifas, PIX e Comprovantes Anti-fraude
| ID | Requisito | Descrição |
| :--- | :--- | :--- |
| **RF-09** | Seleção Múltipla (Faixa Fixa) | Em sorteios de faixa fixa, permitir selecionar **1 ou mais números disponíveis** em um carrinho exibindo o valor total antes de finalizar. |
| **RF-10** | Compra por Quantidade (Faixa Ilimitada) | Em sorteios de faixa ilimitada, permitir informar a **quantidade de cotas** desejada, calculando o total e gerando os números automaticamente no checkout. |
| **RF-11** | Checkout PIX Consolidado | Exigir autenticação antes de gerar o PIX; reservar todos os números do pedido em transação ACID por 3 minutos e gerar um único QR Code PIX (Mercado Pago) no valor total. |
| **RF-12** | Emissão de Comprovante Individual (HMAC-SHA256) | Após confirmação do pagamento, gerar **1 comprovante por rifa** contendo assinatura criptográfica HMAC-SHA256 e QR Code de validação embutido. |
| **RF-13** | Validação de Comprovante (Câmera + Hash) | Permitir ao Administrador validar comprovantes escaneando o QR Code via **câmera do dispositivo** (com pedido de permissão no navegador) ou informando o hash manualmente. |

---

### Módulo D — Painel Administrativo: CMS e Gestão de Sorteios
| ID | Requisito | Descrição |
| :--- | :--- | :--- |
| **RF-14** | Gerenciar Conteúdo da Landing Page | Permitir ao Admin criar, editar, ordenar e remover textos, links de imagens e links de vídeos exibidos em `/`. |
| **RF-15** | Criar Sorteio | Permitir ao Admin criar sorteios configurando título, descrição, preço da cota, data de início, data de encerramento, modo de faixa (`fixed` ou `unlimited`), intervalo (se fixa) e metadados extras. |
| **RF-16** | Editar Sorteio | Permitir editar título, descrição, datas de início/encerramento, status e informações adicionais do sorteio ao longo do tempo. |
| **RF-17** | Venda Física / Baixa Manual | Permitir ao Admin marcar números específicos (ou gerar cota) como vendidos fisicamente por fora, registrando o comprador e emitindo o comprovante oficial com hash e QR Code. |
| **RF-18** | Encerrar Sorteio | Permitir ao Admin encerrar um sorteio, bloqueando imediatamente novas compras ou reservas. |
| **RF-19** | Apuração do Sorteio (Interno ou Físico) | Permitir realizar o sorteio aleatório diretamente pelo sistema (somente números pagos) **ou** registrar o resultado de um sorteio físico externo, exibindo o ganhador. |

---

### Módulo E — Painel Administrativo: Financeiro, Usuários e Evolution API
| ID | Requisito | Descrição |
| :--- | :--- | :--- |
| **RF-20** | Dashboard de Lucratividade | Exibir indicadores financeiros por sorteio e consolidado: receita bruta, vendas online vs. físicas, total de cotas vendidas/pendentes/livres e estimativa de taxas. |
| **RF-21** | Visualizar Números e Participantes | Listar todos os números escolhidos/pagos de um sorteio com filtro por status, origem (online/físico) e busca por nome/CPF/WhatsApp. |
| **RF-22** | Gestão de Usuários | Listar, buscar, visualizar detalhes e gerenciar contas de usuários cadastrados na plataforma. |
| **RF-23** | Perfil e Senha do Administrador | Fornecer tela dedicada no painel Admin para gerenciar informações pessoais e alterar a senha do Administrador. |
| **RF-24** | Conexão WhatsApp (Evolution API) | Permitir ao Admin conectar/desconectar sua conta WhatsApp via QR Code usando a Evolution API e monitorar o status da conexão. |
| **RF-25** | Envio Automático de Comprovante via WhatsApp | Quando conectado via Evolution API, enviar automaticamente o(s) comprovante(s) (texto + hash + imagem/link do QR Code) para o WhatsApp do comprador após confirmação do pagamento. |
| **RF-26** | Contatar Participante via WhatsApp | Permitir ao Admin enviar mensagem direta ou abrir conversa no WhatsApp com qualquer usuário/participante pela interface administrativa. |

---

## 2. Requisitos Não-Funcionais (RNF)

| ID | Categoria | Requisito |
| :--- | :--- | :--- |
| **RNF-01** | **Design System & UI (MUI)** | Interface construída em **React + Material UI (MUI)** com componentes reutilizáveis e desacoplados (`theme`, `components/common`, `features/*`). Paleta de cores obrigatória:<br>• **Primary:** `#75B880`<br>• **Secondary:** `#FFD6D6`<br>• **Warning:** `#E6DE06`<br>• **Danger (`error`):** `#F71400`<br>• **Info:** `#878CCF` |
| **RNF-02** | **Persistência Escalável** | Camada de dados desacoplada via **Repository Pattern** em Go (`sql` compatível com ANSI), operando em SQLite no início e pronta para migração transparente para PostgreSQL. |
| **RNF-03** | **Atomicidade e Concorrência** | Reservas de 1 ou múltiplos números devem ser executadas em transações ACID impedindo venda duplicada (race condition) sob acessos simultâneos. |
| **RNF-04** | **Segurança & Criptografia** | Senhas armazenadas com `bcrypt`; autenticação stateless via JWT com controle de acesso baseado em papéis (RBAC: `user` vs. `admin`); comprovantes assinados com **HMAC-SHA256**. |
| **RNF-05** | **Acesso à Câmera (HTTPS)** | O leitor de QR Code via câmera no navegador (`navigator.mediaDevices.getUserMedia`) exige contexto seguro (**HTTPS** em produção ou `localhost` em desenvolvimento). |
| **RNF-06** | **Resiliência de Integrações** | Falhas ou desconexão da Evolution API nunca podem impedir a confirmação de um pagamento do Mercado Pago; envios de WhatsApp devem ser assíncronos com log de status e possibilidade de reenvio. |
| **RNF-07** | **Containerização** | Serviços gerenciados via Docker e Docker Compose (`backend`, `frontend` e integração opcional/configurável com `evolution-api`), operados via `Makefile`. |
| **RNF-08** | **Responsividade** | Todas as telas (Landing Page, Grade de Sorteios, Comprovante, Scanner de Câmera Admin) devem ser responsivas para dispositivos móveis (*mobile-first*). |
