---
title: SPF, DKIM y DMARC explicados de forma sencilla
date: 2027-01-03
description: Que son SPF, DKIM y DMARC, por que importan para la entregabilidad de tu correo y como configurarlos paso a paso con registros DNS.
tags: tecnico, guia
---

Si envias correos desde tu dominio y no tienes SPF, DKIM ni DMARC configurados, una parte de tus mensajes esta cayendo en spam o directamente no llega. Estos tres protocolos son la base de la autenticacion de correo electronico, y sin ellos cualquier servidor puede hacerse pasar por ti.

## Que hace cada uno

### SPF: quien puede enviar en tu nombre

SPF (Sender Policy Framework) es un registro DNS que lista las IPs autorizadas para enviar correo desde tu dominio. Cuando un servidor recibe un mensaje de tu@tudominio.com, comprueba si la IP de origen esta en esa lista. Si no lo esta, lo marca como sospechoso.

Es como una lista de invitados: solo entra quien esta en la puerta.

### DKIM: el mensaje no se ha alterado

DKIM (DomainKeys Identified Mail) anade una firma criptografica a cada mensaje. El servidor receptor verifica esa firma con una clave publica que tu publicas en tu DNS. Si alguien modifica el mensaje en transito, la firma no cuadra y se detecta.

Es un sello de integridad: garantiza que lo que llego es lo que se envio.

### DMARC: que hacer cuando algo falla

DMARC (Domain-based Message Authentication, Reporting and Conformance) define la politica que aplica el servidor receptor cuando SPF o DKIM fallan. Puede dejar pasar el mensaje, mandarlo a spam o rechazarlo directamente. Ademas, te envia informes para que sepas quien esta usando tu dominio.

Es la regla de juego: tu decides que pasa con los mensajes que no pasan la prueba.

## Por que importan

- **Entregabilidad**: Gmail, Outlook y otros proveedores penalizan los dominios sin autenticacion. Tus correos legitimos acaban en spam.
- **Phishing**: sin estos registros, cualquiera puede enviar correos que parezcan venir de tu dominio. Tus clientes reciben estafas con tu nombre.
- **Reputacion**: cada mensaje no autenticado baja la reputacion de tu dominio. Una vez baja, cuesta meses recuperarla.

## Como configurarlos

Los tres se configuran con registros DNS de tipo TXT en tu proveedor de dominio.

**SPF**: un registro TXT en la raiz del dominio. Ejemplo:

```
v=spf1 include:mail.tudominio.com -all
```

Incluye solo las IPs o servicios que realmente envian correo. El `-all` rechaza todo lo demas.

**DKIM**: genera un par de claves (tu proveedor de correo suele darlo). Publica la clave publica como registro TXT en un subdominio tipo `selector._domainkey.tudominio.com`.

**DMARC**: registro TXT en `_dmarc.tudominio.com`. Ejemplo basico:

```
v=DMARC1; p=quarantine; rua=mailto:dmarc@tudominio.com
```

Empieza con `p=none` para monitorizar sin bloquear, revisa los informes, y sube a `quarantine` o `reject` cuando confirmes que todo esta bien.

## Errores comunes

- **Multiples registros SPF**: solo puede haber uno por dominio. Si tienes dos, ambos fallan.
- **No incluir todos los servicios**: si envias desde tu servidor y desde un servicio externo (newsletter, CRM), ambos deben estar en el SPF.
- **DMARC sin informes**: configurar DMARC sin la direccion `rua` es volar a ciegas. Los informes te dicen que esta pasando.
- **Pasar directamente a reject**: si algo esta mal configurado, bloqueas tu propio correo.

## Configuralo bien desde el principio

Resnia configura SPF, DKIM y DMARC automaticamente para cada dominio que conectas. No necesitas tocar registros DNS a mano ni preocuparte por errores de configuracion. Pruebalo gratis en [app.resnia.com](https://app.resnia.com/signup) y empieza a enviar correo que realmente llega.
