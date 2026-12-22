---
title: Contacts
description: Gestionar contactos, importar/exportar, bloquear y fusionar.
order: 5
date: 2026-01-05
---

## Listar contactos

```bash
curl https://api.resnia.com/v1/contacts \
  -H "Authorization: Bearer rn_token"
```

Busca por nombre, email o teléfono con el parámetro `q`:

```
GET /v1/contacts?q=garcia&limit=10
```

## Crear un contacto

```bash
curl -X POST https://api.resnia.com/v1/contacts \
  -H "Authorization: Bearer rn_token" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "María García",
    "email": "maria@ejemplo.com",
    "phone": "+34612345678"
  }'
```

## Actualizar

```bash
curl -X PATCH https://api.resnia.com/v1/contacts/{id} \
  -H "Authorization: Bearer rn_token" \
  -d '{"name": "María García López"}'
```

## Block / Unblock

Bloquear un contacto impide el procesamiento de sus mensajes entrantes:

```bash
# Bloquear
curl -X POST https://api.resnia.com/v1/contacts/{id}/block \
  -H "Authorization: Bearer rn_token"

# Desbloquear
curl -X DELETE https://api.resnia.com/v1/contacts/{id}/block \
  -H "Authorization: Bearer rn_token"
```

## Merge / Unmerge

Fusiona un contacto duplicado en otro:

```bash
curl -X POST https://api.resnia.com/v1/contacts/{targetId}/merge \
  -H "Authorization: Bearer rn_token" \
  -d '{"sourceId": "01abc..."}'
```

Restaura un contacto fusionado (admin):

```bash
curl -X POST https://api.resnia.com/v1/contacts/{targetId}/unmerge \
  -H "Authorization: Bearer rn_token" \
  -d '{"sourceId": "01abc..."}'
```

## Import / Export

Exporta todos los contactos como CSV:

```bash
curl https://api.resnia.com/v1/contacts/export \
  -H "Authorization: Bearer rn_token" \
  -o contacts.csv
```

Importa desde CSV (admin):

```bash
curl -X POST https://api.resnia.com/v1/contacts/import \
  -H "Authorization: Bearer rn_token" \
  -F "file=@contacts.csv"
```

La respuesta indica cuántos contactos se crearon, actualizaron o ignoraron.
