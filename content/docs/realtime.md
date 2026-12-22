---
title: Real-time
description: WebSocket, push notifications y eventos en tiempo real.
order: 8
date: 2026-01-08
---

## WebSocket

Conéctate al WebSocket para recibir eventos en tiempo real:

```
wss://api.resnia.com/v1/ws
```

Envía el token como primer mensaje o como query param:

```
wss://api.resnia.com/v1/ws?token=rn_tu_token
```

## Eventos recibidos

| Tipo | Descripción |
|------|-------------|
| `message.created` | Nuevo mensaje en una conversación |
| `conversation.updated` | Cambio de estado, asignación o prioridad |
| `typing` | Un agente está escribiendo |
| `stop_typing` | Un agente dejó de escribir |

Formato:

```json
{
  "type": "message.created",
  "data": {
    "id": "01msg...",
    "conversationId": "01conv...",
    "body": "Hola",
    "direction": "inbound"
  }
}
```

## Enviar eventos

Envía `typing` para indicar que estás escribiendo:

```json
{"type": "typing", "conversationId": "01conv..."}
```

## Web Push

Suscríbete a notificaciones push desde el navegador:

```bash
# Obtener clave VAPID
curl https://api.resnia.com/v1/push/key

# Suscribir
curl -X POST https://api.resnia.com/v1/push/subscribe \
  -H "Authorization: Bearer rn_token" \
  -d '{
    "endpoint": "https://fcm.googleapis.com/...",
    "keys": {"p256dh": "...", "auth": "..."}
  }'

# Desuscribir
curl -X POST https://api.resnia.com/v1/push/unsubscribe \
  -d '{"endpoint": "https://fcm.googleapis.com/..."}'
```
