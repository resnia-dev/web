---
title: Webhooks
description: Recibir eventos en tiempo real via HTTP callbacks.
order: 7
date: 2026-01-07
---

## Crear un webhook

```bash
curl -X POST https://api.resnia.com/v1/webhooks \
  -H "Authorization: Bearer rn_token" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://tu-servidor.com/webhook",
    "events": ["message.created", "conversation.updated"]
  }'
```

## Eventos disponibles

| Evento | Se dispara cuando |
|--------|-------------------|
| `message.created` | Se recibe o envía un mensaje |
| `conversation.created` | Se crea una conversación |
| `conversation.updated` | Cambia estado, asignación o prioridad |
| `contact.created` | Se crea un contacto |
| `contact.updated` | Se actualiza un contacto |

## Payload

Cada delivery envía un POST con:

```json
{
  "event": "message.created",
  "timestamp": "2026-12-22T10:00:00Z",
  "data": {
    "id": "01msg...",
    "conversationId": "01conv...",
    "body": "Hola",
    "direction": "inbound",
    "createdAt": "2026-12-22T10:00:00Z"
  }
}
```

## Listar webhooks

```bash
curl https://api.resnia.com/v1/webhooks \
  -H "Authorization: Bearer rn_token"
```

## Deliveries

Consulta el historial de entregas de un webhook:

```bash
curl https://api.resnia.com/v1/webhooks/{id}/deliveries \
  -H "Authorization: Bearer rn_token"
```

Cada delivery muestra: status (success/failed), HTTP response code, número de intentos, y timestamps.

## Retry

Reintenta una entrega fallida:

```bash
curl -X POST https://api.resnia.com/v1/webhooks/{id}/deliveries/{deliveryId}/retry \
  -H "Authorization: Bearer rn_token"
```

## Gestión

```bash
# Actualizar
curl -X PATCH https://api.resnia.com/v1/webhooks/{id} \
  -d '{"url": "https://nuevo-servidor.com/webhook"}'

# Eliminar
curl -X DELETE https://api.resnia.com/v1/webhooks/{id}
```
