---
title: Getting started
description: Tu primera llamada a la API de Resnia en 5 minutos.
order: 1
date: 2026-01-01
---

## Base URL

Todas las llamadas van a:

```
https://api.resnia.com/v1/
```

Las respuestas usan un envelope estándar:

```json
{
  "ok": true,
  "data": { ... }
}
```

Los errores devuelven `ok: false` con un código y mensaje:

```json
{
  "ok": false,
  "error": { "code": "not_found", "message": "Conversation not found" }
}
```

## Crear un workspace

```bash
curl -X POST https://api.resnia.com/v1/pods \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Mi empresa",
    "slug": "mi-empresa",
    "agentName": "Admin",
    "agentEmail": "admin@ejemplo.com",
    "password": "supersecreta123"
  }'
```

## Obtener un token

```bash
curl -X POST https://api.resnia.com/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@ejemplo.com",
    "password": "supersecreta123"
  }'
```

La respuesta incluye un `token` que usarás en todas las llamadas autenticadas.

## Tu primera llamada

Con el token, lista tus conversaciones:

```bash
curl https://api.resnia.com/v1/conversations \
  -H "Authorization: Bearer rn_tu_token_aqui"
```

## Enviar un mensaje

```bash
curl -X POST https://api.resnia.com/v1/conversations/{id}/messages \
  -H "Authorization: Bearer rn_tu_token_aqui" \
  -H "Content-Type: application/json" \
  -d '{
    "body": "Hola, esto es una prueba desde la API"
  }'
```

## Tokens de API

Para integraciones permanentes, crea un token de API en lugar de usar sesiones de login. Los tokens de API tienen prefijo `rn_` y no expiran hasta que los revoques.

Desde la app: **Settings > API Tokens > Create**.

Desde la API:

```bash
curl -X POST https://api.resnia.com/v1/tokens \
  -H "Authorization: Bearer rn_tu_token_admin" \
  -H "Content-Type: application/json" \
  -d '{"label": "Mi integración", "scopes": "read,write"}'
```

## OpenAPI

La especificación completa está disponible en:

```
https://api.resnia.com/v1/openapi.json
```

138 endpoints documentados en formato OpenAPI 3.1. Úsala para generar SDKs, importar en Postman, o alimentar agentes de IA.
