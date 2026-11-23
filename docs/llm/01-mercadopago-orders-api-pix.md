# 01 — Mercado Pago Orders API (`POST /v1/orders`) para PIX Dinâmico

> **Nota para LLMs:** O Mercado Pago recomenda a **Orders API (`/v1/orders`)** para todas as novas integrações de **Checkout Transparente**. Ela substitui gradualmente a antiga `/v1/payments` adicionando suporte a múltiplas transações em um mesmo pedido e melhorias de performance.

---

## 1. Criar Ordem com PIX Dinâmico (`POST /v1/orders`)

### Endpoint
```http
POST https://api.mercadopago.com/v1/orders
```

### Headers Obrigatórios
| Header | Valor | Descrição |
| :--- | :--- | :--- |
| `Authorization` | `Bearer <MP_ACCESS_TOKEN>` | Access Token privado (`APP_USR-...`) de teste ou produção. |
| `Content-Type` | `application/json` | Tipo de conteúdo JSON. |
| `X-Idempotency-Key` | `<UUID-v4>` | **Obrigatório.** Garante que a mesma cobrança não seja duplicada em caso de retry de rede. |

### Exemplo de Request Body (PIX Online)
> **Atenção para LLMs:** Diferente da Payments API (onde `transaction_amount` é um número `float64`), na **Orders API** os campos `total_amount` e `amount` são enviados como **`string` decimal** (ex: `"10.00"`).

```json
{
  "type": "online",
  "total_amount": "10.00",
  "external_reference": "raffle_number_42",
  "description": "Sorteio Online - Número 42",
  "payer": {
    "email": "comprador@exemplo.com"
  },
  "transactions": {
    "payments": [
      {
        "amount": "10.00",
        "payment_method": {
          "id": "pix",
          "type": "bank_transfer"
        }
      }
    ]
  }
}
```

### Exemplo de Response (`201 Created`)
Na Orders API, os dados do QR Code PIX retornam dentro de `transactions.payments[0].payment_method`:

```json
{
  "id": "ORD01J8Z9X2K3M4N5P6Q7R8S9T0V",
  "type": "online",
  "total_amount": "10.00",
  "external_reference": "raffle_number_42",
  "status": "action_required",
  "status_detail": "waiting_transfer",
  "transactions": {
    "payments": [
      {
        "id": "PAY01J8Z9X2K3M4N5P6Q7R8S9T0V",
        "amount": "10.00",
        "status": "action_required",
        "status_detail": "waiting_transfer",
        "payment_method": {
          "id": "pix",
          "type": "bank_transfer",
          "qr_code": "00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-426655440000520400005303986540510.005802BR5913MERCADOPAGO6009SAOPAULO62070503***6304E2CA",
          "qr_code_base64": "iVBORw0KGgoAAAANSUhEUgAABRQAAAUUCAYAAACu5p7o...",
          "ticket_url": "https://www.mercadopago.com.br/payments/123456789/ticket?caller_id=123456&hash=abc"
        }
      }
    ]
  }
}
```

### Campos Importantes da Resposta
- `id`: Identificador único da Order (começa com `ORD...`).
- `status`:
  - `"action_required"` (com `status_detail: "waiting_transfer"`): QR Code PIX gerado, aguardando pagamento pelo comprador.
  - `"processed"` (com `status_detail: "accredited"`): PIX pago e aprovado!
  - `"cancelled"` / `"expired"`: Ordem cancelada ou expirada.
- `transactions.payments[0].payment_method.qr_code`: String EMV do PIX ("PIX Copia e Cola").
- `transactions.payments[0].payment_method.qr_code_base64`: Imagem PNG do QR Code codificada em Base64 (para exibir no HTML: `<img src="data:image/png;base64,{{qr_code_base64}}" />`).
- `transactions.payments[0].payment_method.ticket_url`: URL hospedada pelo Mercado Pago com o QR Code.

---

## 2. Consultar Status de uma Order (`GET /v1/orders/{id}`)

Sempre que recebermos um Webhook ou quisermos verificar o status de um pagamento:

```http
GET https://api.mercadopago.com/v1/orders/{order_id}
Authorization: Bearer <MP_ACCESS_TOKEN>
```

Se o retorno trouxer `status == "processed"` (ou `transactions.payments[0].status == "processed"` / `"approved"`), o pagamento foi confirmado e o número do sorteio deve ser marcado como **`paid`**.

---

## 3. Webhook para Orders API

No painel do Mercado Pago Developers (**Suas integrações > Webhooks**), ative o evento/tópico **`Orders` (`order`)** apontando para a URL pública do backend:
`https://seu-dominio.com/api/webhooks/mercadopago`

### Payload Enviado pelo Mercado Pago ao Webhook
```json
{
  "action": "order.processed",
  "api_version": "v1",
  "data": {
    "id": "ORD01J8Z9X2K3M4N5P6Q7R8S9T0V"
  },
  "date_created": "2026-11-21T17:00:00Z",
  "live_mode": false,
  "type": "order",
  "user_id": 123456789
}
```

### Fluxo de Processamento no Backend Go (`POST /api/webhooks/mercadopago`)
1. Recebe o JSON do Webhook e extrai `type` (`"order"`) e `data.id` (`"ORD..."`).
2. Consulta `GET https://api.mercadopago.com/v1/orders/{data.id}` usando o `MP_ACCESS_TOKEN`.
3. Verifica se `status == "processed"` (ou se algum pagamento dentro de `transactions.payments` está `"processed"` / `"approved"`).
4. Localiza o número do sorteio pelo `external_reference` (ex: `"raffle_number_42"`) ou pelo `order_id` salvo e atualiza seu estado para **`paid`**.
5. Responde `200 OK` ao Mercado Pago.
