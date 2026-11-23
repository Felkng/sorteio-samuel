# 02 — Mercado Pago Payments API (`POST /v1/payments`) para PIX Dinâmico

> **Nota para LLMs:** A **Payments API (`/v1/payments`)** é a API tradicional do **Checkout Transparente** do Mercado Pago. Embora o Mercado Pago recomende a nova `/v1/orders` para novas integrações, a `/v1/payments` continua 100% funcional, muito estável e possui uma vantagem prática para testes: permite enviar a `notification_url` (URL do Webhook) diretamente no corpo de cada requisição JSON.

---

## 1. Criar Pagamento PIX Dinâmico (`POST /v1/payments`)

### Endpoint
```http
POST https://api.mercadopago.com/v1/payments
```

### Headers Obrigatórios
| Header | Valor | Descrição |
| :--- | :--- | :--- |
| `Authorization` | `Bearer <MP_ACCESS_TOKEN>` | Access Token privado (`APP_USR-...`). |
| `Content-Type` | `application/json` | Tipo de conteúdo JSON. |
| `X-Idempotency-Key` | `<UUID-v4>` | **Obrigatório.** Chave única por tentativa de pagamento. |

### Exemplo de Request Body
> **Atenção para LLMs:** Diferente da Orders API, na Payments API o campo `transaction_amount` é um **`float64` numérico** (ex: `10.00`).

```json
{
  "transaction_amount": 10.00,
  "description": "Sorteio Online - Número 42",
  "payment_method_id": "pix",
  "external_reference": "raffle_number_42",
  "notification_url": "https://seu-dominio.com/api/webhooks/mercadopago",
  "payer": {
    "email": "comprador@exemplo.com",
    "first_name": "João",
    "last_name": "Silva"
  }
}
```

### Exemplo de Response (`201 Created`)
Na Payments API, os dados do QR Code PIX retornam dentro de `point_of_interaction.transaction_data`:

```json
{
  "id": 9876543210,
  "status": "pending",
  "status_detail": "pending_waiting_transfer",
  "transaction_amount": 10.0,
  "description": "Sorteio Online - Número 42",
  "payment_method_id": "pix",
  "external_reference": "raffle_number_42",
  "point_of_interaction": {
    "type": "PIX",
    "transaction_data": {
      "qr_code": "00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-426655440000520400005303986540510.005802BR5913MERCADOPAGO6009SAOPAULO62070503***6304E2CA",
      "qr_code_base64": "iVBORw0KGgoAAAANSUhEUgAABRQAAAUUCAYAAACu5p7o...",
      "ticket_url": "https://www.mercadopago.com.br/payments/9876543210/ticket?caller_id=123456&hash=xyz"
    }
  }
}
```

### Campos Importantes da Resposta
- `id`: ID numérico do pagamento (`int64`, ex: `9876543210`).
- `status`:
  - `"pending"` (`status_detail: "pending_waiting_transfer"`): Aguardando pagamento do PIX.
  - `"approved"` (`status_detail: "accredited"`): PIX pago e confirmado!
  - `"cancelled"` / `"rejected"`: Cancelado, expirado ou rejeitado.
- `point_of_interaction.transaction_data.qr_code`: Código PIX Copia e Cola.
- `point_of_interaction.transaction_data.qr_code_base64`: Imagem PNG do QR Code em Base64.
- `point_of_interaction.transaction_data.ticket_url`: Link externo do Mercado Pago com o QR Code.

---

## 2. Consultar Status de um Pagamento (`GET /v1/payments/{id}`)

```http
GET https://api.mercadopago.com/v1/payments/{payment_id}
Authorization: Bearer <MP_ACCESS_TOKEN>
```

Se `status == "approved"`, o pagamento está confirmado e o número do sorteio deve ser marcado como **`paid`**.

---

## 3. Webhook para Payments API

### Payload Enviado pelo Mercado Pago ao Webhook
```json
{
  "action": "payment.updated",
  "api_version": "v1",
  "data": {
    "id": "9876543210"
  },
  "date_created": "2026-11-21T17:05:00Z",
  "id": 1122334455,
  "live_mode": false,
  "type": "payment",
  "user_id": "123456789"
}
```

*(Nota: O Mercado Pago também pode enviar query params na URL do webhook como `?data.id=9876543210&type=payment` ou `?id=9876543210&topic=payment`. Nosso handler no Gin suporta tanto o body JSON quanto os query params!)*
