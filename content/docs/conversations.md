---
title: Conversations
description: Crear, listar, actualizar y gestionar conversaciones.
order: 3
date: 2026-01-03
---

## Listar conversaciones

```bash
curl https://api.resnia.com/v1/conversations \
  -H "Authorization: Bearer rn_token"
```

Soporta paginación por cursor:

```
GET /v1/conversations?limit=25&after=cursor_abc
```

## Crear una conversación

```bash
curl -X POST https://api.resnia.com/v1/conversations \
  -H "Authorization: Bearer rn_token" \
  -H "Content-Type: application/json" \
  -d '{
    "contactId": "01abc...",
    "inboxId": "01def...",
    "subject": "Consulta sobre pedido"
  }'
```

## Obtener una conversación

```bash
curl https://api.resnia.com/v1/conversations/{id} \
  -H "Authorization: Bearer rn_token"
```

## Actualizar

```bash
curl -X PATCH https://api.resnia.com/v1/conversations/{id} \
  -H "Authorization: Bearer rn_token" \
  -H "Content-Type: application/json" \
  -d '{"status": "resolved", "priority": "high"}'
```

## Marcar como leída / no leída

```bash
# Leída
curl -X POST https://api.resnia.com/v1/conversations/{id}/read \
  -H "Authorization: Bearer rn_token"

# No leída
curl -X DELETE https://api.resnia.com/v1/conversations/{id}/read \
  -H "Authorization: Bearer rn_token"
```

## Bulk update

Actualiza hasta 100 conversaciones a la vez:

```bash
curl -X POST https://api.resnia.com/v1/conversations/bulk \
  -H "Authorization: Bearer rn_token" \
  -H "Content-Type: application/json" \
  -d '{
    "ids": ["01abc...", "01def..."],
    "status": "resolved"
  }'
```

## Labels

```bash
# Listar labels de una conversación
curl https://api.resnia.com/v1/conversations/{id}/labels

# Añadir label
curl -X POST https://api.resnia.com/v1/conversations/{id}/labels \
  -d '{"labelId": "01ghi..."}'

# Quitar label
curl -X DELETE https://api.resnia.com/v1/conversations/{id}/labels/{labelId}
```

## Merge y split

Combina dos conversaciones:

```bash
curl -X POST https://api.resnia.com/v1/conversations/{targetId}/merge \
  -H "Authorization: Bearer rn_token" \
  -d '{"sourceId": "01abc..."}'
```

Divide una conversación a partir de un mensaje:

```bash
curl -X POST https://api.resnia.com/v1/conversations/{id}/split \
  -H "Authorization: Bearer rn_token" \
  -d '{"messageId": "01msg...", "subject": "Nuevo hilo"}'
```

## Watchers

Los watchers reciben notificaciones de una conversación aunque no estén asignados.

```bash
# Listar watchers
curl https://api.resnia.com/v1/conversations/{id}/watchers

# Toggle watch
curl -X POST https://api.resnia.com/v1/conversations/{id}/watch
```

## Export

Exporta el historial como texto plano:

```bash
curl https://api.resnia.com/v1/conversations/{id}/export \
  -H "Authorization: Bearer rn_token"
```

## Contadores

```bash
curl https://api.resnia.com/v1/conversations/counts
```

Devuelve el número de conversaciones por estado: `open`, `pending`, `resolved`, `snoozed`.
