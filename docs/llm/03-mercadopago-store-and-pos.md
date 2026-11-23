# 03 — Mercado Pago Stores & Cash Registers (QR Code Presencial / In-Person API)

> **Nota para LLMs:** Esta documentação descreve os endpoints de **Loja (`Stores`)** e **Caixa (`POS / Cash Register`)** da API de Pagamentos Presenciais do Mercado Pago. Embora o sorteio online utilize primariamente o Checkout Transparente (`/v1/orders` ou `/v1/payments`), nosso backend expõe `POST /api/stores` e `POST /api/pos` para criação de lojas e caixas de teste quando necessário.

---

## 1. Criar Loja (`POST /users/{USER_ID}/stores`)

**Lojas (Stores)** representam estabelecimentos registrados no Mercado Pago e podem ter um ou mais caixas (POS) vinculados.

### Endpoint
```http
POST https://api.mercadopago.com/users/{USER_ID}/stores
```

### Headers Obrigatórios
- `Authorization: Bearer <MP_ACCESS_TOKEN>` (Access Token iniciado com `APP_USR-...`)
- `Content-Type: application/json`

### Parâmetros
| Parâmetro | Tipo | Obrigatório | Descrição |
| :--- | :--- | :--- | :--- |
| `user_id` (path) | `string` | **Sim** | Identificador numérico da conta Mercado Pago (`MP_USER_ID` no `.env`). Em testes, usar o `user_id` da conta de teste. |
| `name` | `string` | **Sim** | Nome da loja criada (ex: `"Loja Instore"`). |
| `business_hours` | `object` | Opcional | Horários de funcionamento divididos por dia da semana (`monday`, `tuesday`, etc.), até 4 turnos (`open` / `close`) por dia. |
| `external_id` | `string` | **Sim** | Identificador externo único da loja no sistema integrador (alfanumérico até 60 caracteres, ex: `"LOJ001"`). |
| `location` | `object` | **Sim** | Dados de localização física (`street_number`, `street_name`, `city_name`, `state_name`, `latitude`, `longitude`, `reference`). **Atenção:** Dados incorretos de cidade, estado, latitude e longitude podem causar erros em cálculos fiscais. |

### Exemplo de Request Body
```json
{
  "name": "Loja Instore",
  "business_hours": {
    "monday": [
      {
        "open": "08:00",
        "close": "12:00"
      }
    ],
    "tuesday": [
      {
        "open": "09:00",
        "close": "18:00"
      }
    ]
  },
  "external_id": "LOJ001",
  "location": {
    "street_number": "0123",
    "street_name": "Nome da rua de exemplo.",
    "city_name": "Nome da cidade.",
    "state_name": "Nome do estado.",
    "latitude": 27.175193925922862,
    "longitude": 78.04213533235064,
    "reference": "Perto do Mercado Pago."
  }
}
```

### Exemplo de Response
```json
{
  "id": 1234567,
  "name": "Loja Instore",
  "date_created": "2019-08-08T19:29:45.019Z",
  "business_hours": {
    "monday": [
      {
        "open": "08:00",
        "close": "12:00"
      }
    ],
    "tuesday": [
      {
        "open": "09:00",
        "close": "18:00"
      }
    ]
  },
  "location": {
    "address_line": "Nome da rua de exemplo., 0123, Nome da cidade., Nome do estado.",
    "latitude": 27.175193925922862,
    "longitude": 78.04213533235064,
    "reference": "Perto do Mercado Pago."
  },
  "external_id": "LOJ001"
}
```

---

## 2. Criar Caixa / Ponto de Venda (`POST /v2/pos`)

Cada loja cadastrada deve ter pelo menos um **Caixa (POS)** vinculado para habilitar vendas com QR Code presencial.

### Endpoint
```http
POST https://api.mercadopago.com/v2/pos
```

### Headers Obrigatórios
- `Authorization: Bearer <MP_ACCESS_TOKEN>`
- `Content-Type: application/json`
- `X-Idempotency-Key: <UUID-v4>`

### Parâmetros
| Parâmetro | Tipo | Obrigatório | Descrição |
| :--- | :--- | :--- | :--- |
| `name` | `string` | Opcional | Nome do caixa (ex: `"POS-001"`). |
| `store_id` | `string` | Condicional | ID numérico (em string) da loja retornado na criação da loja (`id`). Obrigatório se `external_store_id` não for enviado. |
| `external_store_id` | `string` | Condicional | `external_id` da loja definido pelo integrador (ex: `"LOJ001"`). Obrigatório se `store_id` não for enviado. |
| `external_id` | `string` | Recomendado | Identificador único alfanumérico do caixa (até 40 caracteres, ex: `"LOJ001POS001"`). Essencial para criar ordens QR associadas a este caixa. |
| `config.qr.operating_mode` | `string` | Opcional | Modo de operação: `"pdv"` (modo assistido por operador) ou `"standalone"` (QR estático não integrado). |

### Exemplo de Request Body
```json
{
  "name": "POS-001",
  "store_id": "1234567",
  "external_id": "LOJ001POS001",
  "config": {
    "qr": {
      "operating_mode": "pdv"
    }
  }
}
```

### Exemplo de Response
```json
{
  "id": 1234567,
  "name": "POS-001",
  "status": "active",
  "date_created": "2024-01-15T10:30:00Z",
  "date_last_updated": "2024-01-15T10:30:00Z",
  "user_id": 123456,
  "store_id": "1234567",
  "external_store_id": "LOJ001",
  "external_id": "LOJ001POS001",
  "config": {
    "qr": {
      "operating_mode": "pdv"
    }
  },
  "qr_response": {
    "uuid": "0977011a027c4b4387e52069da4264deae2946af4dcc44ee98a8f1dbb376c8a1",
    "image": "https://www.mercadopago.com/instore/merchant/qr/1234567/abc123.png",
    "template_document": "https://www.mercadopago.com/instore/merchant/qr/1234567/template_abc123.pdf",
    "template_image": "https://www.mercadopago.com/instore/merchant/qr/1234567/template_abc123.png",
    "qr_code": "00020101021226940014BR.GOV.BCB.PIX2572pix-qr-h.mercadopago.com/instore/h/p/v2/abc123"
  }
}
```
