---
title: Authentication
description: Tokens de API, scopes, sesiones y autenticación multifactor.
order: 2
date: 2026-01-02
---

## Métodos de autenticación

Resnia soporta dos tipos de credenciales:

- **Sesiones**: tokens temporales obtenidos via `POST /v1/auth/login`. Expiran y se pueden refrescar con `POST /v1/auth/refresh`.
- **Tokens de API**: tokens permanentes con prefijo `rn_` creados desde Settings o via `POST /v1/tokens`. No expiran hasta que se revocan.

Ambos se envían igual:

```
Authorization: Bearer rn_tu_token
```

## Scopes

Cada token tiene scopes que limitan qué puede hacer:

| Scope | Permite |
|-------|---------|
| `read` | Listar y leer recursos |
| `write` | Crear y modificar recursos |
| `admin` | Operaciones administrativas (eliminar, configurar) |

Los scopes se acumulan. Un token con `read,write` puede leer y escribir, pero no eliminar.

## Login

```bash
curl -X POST https://api.resnia.com/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@ejemplo.com", "password": "secreto"}'
```

```json
{
  "ok": true,
  "data": {
    "token": "rn_abc123...",
    "expiresAt": "2026-01-15T10:00:00Z",
    "agent": { "id": "01abc...", "name": "Admin", "role": "admin" },
    "pod": { "slug": "mi-empresa", "plan": "pro" }
  }
}
```

Si el agente tiene TOTP activado, el login devuelve un `challengeToken` en lugar del token final. Completa con:

```bash
curl -X POST https://api.resnia.com/v1/auth/totp-verify \
  -H "Content-Type: application/json" \
  -d '{"challengeToken": "ch_...", "code": "123456"}'
```

## Refresh

Los tokens de sesión expiran. Refresca antes de que caduquen:

```bash
curl -X POST https://api.resnia.com/v1/auth/refresh \
  -H "Authorization: Bearer rn_token_actual"
```

Revoca el token actual y devuelve uno nuevo.

## Tokens de API

Crea un token permanente (requiere scope admin):

```bash
curl -X POST https://api.resnia.com/v1/tokens \
  -H "Authorization: Bearer rn_admin_token" \
  -H "Content-Type: application/json" \
  -d '{"label": "CI/CD", "scopes": "read,write"}'
```

### Rotación

Rota un token sin downtime — el antiguo sigue funcionando durante un periodo de gracia:

```bash
curl -X POST https://api.resnia.com/v1/tokens/{id}/rotate \
  -H "Authorization: Bearer rn_admin_token" \
  -H "Content-Type: application/json" \
  -d '{"sunsetHours": 24}'
```

## Sesiones activas

Lista todas las sesiones de un agente:

```bash
curl https://api.resnia.com/v1/me/sessions \
  -H "Authorization: Bearer rn_token"
```

Revoca una sesión específica:

```bash
curl -X DELETE https://api.resnia.com/v1/me/sessions/{id} \
  -H "Authorization: Bearer rn_token"
```

## Errores de autenticación

| Código | Significado |
|--------|-------------|
| `401` | Token inválido, expirado o revocado |
| `403` | Token válido pero sin el scope necesario |
| `429` | Rate limit superado |
