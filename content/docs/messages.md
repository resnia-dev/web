---
title: Messages
description: Enviar, buscar, reaccionar y fijar mensajes.
order: 4
date: 2026-01-04
---

## Listar mensajes

```bash
curl https://api.resnia.com/v1/conversations/{id}/messages \
  -H "Authorization: Bearer rn_token"
```

Paginación por cursor con `limit` y `after`.

## Enviar un mensaje

```bash
curl -X POST https://api.resnia.com/v1/conversations/{id}/messages \
  -H "Authorization: Bearer rn_token" \
  -H "Content-Type: application/json" \
  -d '{"body": "Hola, ¿en qué puedo ayudarte?"}'
```

El mensaje se envía por el canal asociado a la conversación (email, WhatsApp, etc.).

## Obtener un mensaje

```bash
curl https://api.resnia.com/v1/messages/{msgId} \
  -H "Authorization: Bearer rn_token"
```

## Editar un mensaje

```bash
curl -X PATCH https://api.resnia.com/v1/messages/{msgId} \
  -H "Authorization: Bearer rn_token" \
  -d '{"body": "Texto corregido"}'
```

## Buscar mensajes

Busca en todas las conversaciones del workspace:

```bash
curl "https://api.resnia.com/v1/messages/search?q=factura" \
  -H "Authorization: Bearer rn_token"
```

Mínimo 2 caracteres.

## Reactions

Toggle de emoji en un mensaje:

```bash
curl -X POST https://api.resnia.com/v1/messages/{msgId}/reactions \
  -H "Authorization: Bearer rn_token" \
  -d '{"emoji": "👍"}'
```

Si la reacción ya existe, se elimina (toggle). Lista las reacciones de un mensaje:

```bash
curl https://api.resnia.com/v1/messages/{msgId}/reactions
```

## Pin

Fija o desfija un mensaje (toggle):

```bash
curl -X POST https://api.resnia.com/v1/messages/{msgId}/pin \
  -H "Authorization: Bearer rn_token"
```

## Scheduled messages

Programa un mensaje para envío futuro:

```bash
curl -X POST https://api.resnia.com/v1/conversations/{id}/scheduled \
  -H "Authorization: Bearer rn_token" \
  -d '{
    "body": "Recordatorio: tu cita es mañana",
    "sendAt": "2026-12-25T09:00:00Z"
  }'
```

Lista los mensajes programados:

```bash
# De una conversación
curl https://api.resnia.com/v1/conversations/{id}/scheduled

# De todo el workspace
curl https://api.resnia.com/v1/scheduled
```

Cancela un mensaje programado:

```bash
curl -X DELETE https://api.resnia.com/v1/conversations/{id}/scheduled/{schedId}
```
