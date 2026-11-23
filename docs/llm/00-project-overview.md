# 00 — Visão Geral do Projeto: Sorteio Online com PIX (Go + Gin + Mercado Pago)

## 1. Objetivo do Sistema
Construir uma aplicação web de **Sorteio Online** onde qualquer pessoa pode:
1. Acessar o site e visualizar os números disponíveis do sorteio.
2. Escolher um número disponível e informar seus dados básicos (ex: nome e e-mail).
3. Receber instantaneamente na tela um **QR Code PIX dinâmico** (imagem Base64 + código PIX "Copia e Cola") gerado pela API do Mercado Pago.
4. Realizar o pagamento no aplicativo do seu banco.
5. Assim que o Mercado Pago confirmar o pagamento via **Webhook** (ou consulta de status), o sistema efetiva a compra e marca o número como **PAGO/ESCOLHIDO** definitivamente para aquele participante.

---

## 2. Máquina de Estados de um Número do Sorteio

Cada número do sorteio transita pelos seguintes estados:

```mermaid
stateDiagram-v2
    [*] --> available : Número livre
    available --> pending : Usuário escolhe o número e gera PIX (Order/Payment criado)
    pending --> paid : Webhook do Mercado Pago confirma pagamento aprovado
    pending --> available : PIX expira ou pagamento é cancelado
    paid --> [*] : Número confirmado para o comprador
```

| Status | Descrição |
| :--- | :--- |
| `available` | Número livre para escolha por qualquer visitante. |
| `pending` | Número reservado temporariamente aguardando pagamento do QR Code PIX gerado (`order_id` ou `payment_id` vinculado via `external_reference`). |
| `paid` | Pagamento confirmado pelo Mercado Pago (`status == "approved"` ou `"processed"`). O número pertence definitivamente ao comprador. |

---

## 3. Comparativo Arquitetural das APIs do Mercado Pago

O Mercado Pago possui múltiplas soluções. Este guia resume por que utilizamos o **Checkout Transparente (`Orders API /v1/orders` e `Payments API /v1/payments`)** para o sorteio online:

| Solução Mercado Pago | Endpoints Principais | Redireciona o Usuário? | Retorna QR Code PIX direto no JSON? | Suporta Webhook? | Recomendação para o Sorteio Online |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Checkout Transparente (Orders API)** | `POST /v1/orders`<br>`GET /v1/orders/{id}` | **Não** (100% no nosso site) | **Sim** (`qr_code` e `qr_code_base64`) | **Sim** (tópico `order`) | **RECOMENDADO (Nova API principal do Mercado Pago para novas integrações)** |
| **Checkout Transparente (Payments API)** | `POST /v1/payments`<br>`GET /v1/payments/{id}` | **Não** (100% no nosso site) | **Sim** (`qr_code` e `qr_code_base64`) | **Sim** (tópico `payment` + `notification_url` por request) | **RECOMENDADO / ESTÁVEL (API clássica, aceita `notification_url` direto no payload)** |
| **Checkout Bricks** | SDK JS Frontend + `/v1/payments` ou `/v1/orders` | Não, mas usa UI/iframe do Mercado Pago | Renderizado pelo componente JS Status Screen Brick | Sim | Opcional caso queira formulário pré-construído pelo MP no frontend. |
| **Checkout Pro** | `POST /checkout/preferences` | **Sim** (envia o cliente para o site do MP via `init_point`) | **Não** (só mostra o PIX lá no site do MP) | Sim | **Não recomendado** para rifa/sorteio rápido devido à perda de conversão no redirect. |
| **QR Code Presencial (In-Person / Instore)** | `POST /users/{id}/stores`<br>`POST /v2/pos` | Não (focado em caixa físico / PDV) | Retorna QR estático do caixa (`pos`) ou dinâmico de loja física | Sim | Voltado para estabelecimentos físicos com endereço e caixa registradora. Mantido no projeto apenas para referência e testes. |

---

## 4. Como Vincular o Pagamento ao Número do Sorteio (`external_reference`)

Em todas as chamadas de criação de pagamento/ordem no Mercado Pago (`POST /v1/orders` ou `POST /v1/payments`), enviamos o campo:

```json
"external_reference": "raffle_number_42"
```

Quando o Mercado Pago dispara o **Webhook** (`POST /api/webhooks/mercadopago`), ele envia apenas o `id` da transação (`data.id`). Nosso backend então:
1. Chama `GET /v1/orders/{data.id}` (ou `GET /v1/payments/{data.id}`) autenticado com o `MP_ACCESS_TOKEN`.
2. Verifica na fonte da verdade se o status do pagamento é `processed`/`approved`.
3. Lê o número do sorteio através do `external_reference` (ou do mapeamento pelo ID da transação) e marca o número como `paid`.
