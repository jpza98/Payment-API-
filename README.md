# 💳 Payment API — Go + MongoDB

API de pagamentos construída com Golang (Gin) + MongoDB.

## 🚀 Como rodar

```bash
# 1. Entre no projeto
cd payment-api

# 2. Copie o arquivo de variáveis
cp .env.example .env

# 3. Instale as dependências
go mod tidy

# 4. Rode (com MongoDB local ou Atlas)
go run main.go
```

## 📡 Endpoints

| Método | Rota | Descrição |
|--------|------|-----------|
| GET | `/health` | Health check |
| POST | `/webhook` | Recebe eventos do gateway |
| POST | `/api/v1/payments` | Criar pagamento |
| GET | `/api/v1/payments` | Listar pagamentos |
| GET | `/api/v1/payments/:id` | Buscar pagamento |
| PATCH | `/api/v1/payments/:id/status` | Atualizar status |
| POST | `/api/v1/payments/:id/refund` | Estornar pagamento |

Todas as rotas `/api/v1/*` requerem `Authorization: Bearer <token>` no header.

## 📦 Exemplo de requisição

### Criar pagamento

```bash
curl -X POST http://localhost:8080/api/v1/payments \
  -H "Authorization: Bearer SEU_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "pedido-123-tentativa-1",
    "user_id": "user_abc",
    "amount": 99.90,
    "currency": "BRL",
    "description": "Assinatura Pro - Março 2025",
    "method": "pix",
    "metadata": {
      "order_id": "pedido-123"
    }
  }'
```

### Listar pagamentos de um usuário

```bash
curl "http://localhost:8080/api/v1/payments?user_id=user_abc&status=completed" \
  -H "Authorization: Bearer SEU_TOKEN"
```

### Estornar pagamento

```bash
curl -X POST http://localhost:8080/api/v1/payments/ID_DO_PAGAMENTO/refund \
  -H "Authorization: Bearer SEU_TOKEN"
```

## 🏗️ Estrutura do projeto

```
payment-api/
├── main.go               # Entrypoint
├── config/
│   └── db.go             # Conexão MongoDB
├── models/
│   └── payment.go        # Structs e tipos
├── handlers/
│   └── payment.go        # Lógica dos endpoints
├── routes/
│   └── routes.go         # Registro de rotas
├── middleware/
│   └── auth.go           # JWT middleware
├── .env.example
└── go.mod
```

## 🔒 Segurança

- **Idempotência**: toda criação de pagamento exige `idempotency_key` — protege contra cobranças duplicadas
- **JWT**: rotas protegidas com Bearer token
- **Webhook**: valide sempre a assinatura do gateway (ex: Stripe-Signature)
- Em produção: use HTTPS, defina `JWT_SECRET` forte, use MongoDB Atlas com TLS

## 🔌 Integrando com um gateway real

No arquivo `handlers/payment.go`, substitua a função `simulateGateway` pela chamada real ao gateway:

- **Mercado Pago**: `import "github.com/mercadopago/sdk-go/pkg/mercadopago"`
- **Stripe**: `import "github.com/stripe/stripe-go/v76"`

## 📊 Modelo de dados (Payment)

```json
{
  "id": "65f1a2b3c4d5e6f7a8b9c0d1",
  "idempotency_key": "pedido-123-tentativa-1",
  "user_id": "user_abc",
  "amount": 99.90,
  "currency": "BRL",
  "description": "Assinatura Pro",
  "status": "completed",
  "method": "pix",
  "gateway_id": "gw_65f1a2b3c4d5e6f7a8b9c0d1",
  "metadata": { "order_id": "pedido-123" },
  "created_at": "2025-03-15T10:30:00Z",
  "updated_at": "2025-03-15T10:30:01Z"
}
```

**Status possíveis:** `pending` → `completed` | `failed` | `refunded`  
**Métodos suportados:** `pix`, `credit_card`, `boleto`
