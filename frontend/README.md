# Frontend — Vue 3 + TypeScript

Consome a Payment API (Go). Rode a API em `localhost:8080` antes.

## Comandos

```bash
cd frontend
npm install
npm run dev
```

Abre em `http://localhost:5173`. O Vite faz proxy de `/api` e `/auth` para `http://localhost:8080`.

## Fluxo

1. Informe um **user_id** e clique em **Entrar** (chama `GET /auth/token`, guarda o token).
2. Liste e crie pagamentos; use **Estornar** em pagamentos concluídos.
