---
title: Channels
description: Configurar canales de email y WhatsApp.
order: 6
date: 2026-01-06
---

## Canales soportados

Resnia conecta con tus canales de comunicación a través de **inboxes**. Cada inbox es una conexión a un canal:

- **Email** (IMAP/SMTP) — cualquier proveedor
- **Gmail** (OAuth2) — conexión directa con Google
- **WhatsApp** (via QR) — WhatsApp Business o personal

## Listar inboxes

```bash
curl https://api.resnia.com/v1/inboxes \
  -H "Authorization: Bearer rn_token"
```

## Crear un inbox

```bash
curl -X POST https://api.resnia.com/v1/inboxes \
  -H "Authorization: Bearer rn_token" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Soporte",
    "channel": "email",
    "config": {
      "imapHost": "imap.gmail.com",
      "imapPort": 993,
      "smtpHost": "smtp.gmail.com",
      "smtpPort": 465,
      "email": "soporte@empresa.com",
      "password": "app_password"
    }
  }'
```

## Autoconfig

Detecta automáticamente la configuración IMAP/SMTP de un dominio:

```bash
curl "https://api.resnia.com/v1/inboxes/autoconfig?domain=gmail.com" \
  -H "Authorization: Bearer rn_token"
```

## Conectar / Desconectar

```bash
# Conectar (inicia la sincronización)
curl -X POST https://api.resnia.com/v1/inboxes/{id}/connect

# Desconectar
curl -X POST https://api.resnia.com/v1/inboxes/{id}/disconnect
```

## Estado de conexión

```bash
curl https://api.resnia.com/v1/inboxes/{id}/status
```

Devuelve el estado del adaptador (connected, disconnected, error) y detalles de la última actividad.

## Logs de conexión

```bash
curl https://api.resnia.com/v1/inboxes/{id}/logs
```

Historial de eventos de conexión (connect, disconnect, error, sync).

## WhatsApp: QR code

Para conectar WhatsApp, obtén el código QR:

```bash
curl https://api.resnia.com/v1/inboxes/{id}/qr
```

Escanea el QR desde WhatsApp > Dispositivos vinculados.

## Gmail: OAuth2

Para Gmail, inicia el flujo OAuth desde la app:

```
GET /v1/oauth/google/start?inboxId={id}
```

Redirige al usuario a Google para autorizar. El callback completa la conexión automáticamente.
