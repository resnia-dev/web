---
title: "Arquitectura multi-tenant con pods: como Resnia aisla los datos de cada cliente"
date: 2027-02-10
description: "Detalle tecnico de como Resnia usa una arquitectura de pods para aislar completamente los datos de cada equipo sin compartir bases de datos."
tags: [engineering, tecnico]
---

La mayoria de plataformas SaaS usan una base de datos compartida para todos los clientes. Es mas barato, mas facil de mantener y funciona bien hasta que no funciona: una consulta mal optimizada de un cliente afecta a todos, y una brecha de seguridad expone datos de toda la plataforma.

Resnia usa un modelo diferente: pods aislados por cliente.

## Que es un pod en Resnia

Un pod es una instancia independiente que contiene todo lo que un equipo necesita: su base de datos, su almacenamiento de archivos, sus claves de cifrado y su configuracion. Cada pod corre como un proceso separado con su propio espacio de memoria.

No es multitenancy con esquemas separados en la misma base de datos. Es aislamiento real a nivel de proceso.

## Por que pods y no contenedores

Los contenedores anaden una capa de abstraccion que tiene sentido cuando necesitas orquestar cientos de servicios diferentes. Pero cuando cada instancia ejecuta el mismo binario con distinta configuracion, el overhead de un contenedor no aporta valor.

Los pods de Resnia son procesos Go compilados estaticamente. Arrancan en milisegundos, consumen poca memoria y se pueden migrar entre servidores copiando un binario y una carpeta de datos.

## Ventajas para el cliente

**Aislamiento total.** Si otro cliente sufre un pico de trafico o un problema tecnico, tu pod no se ve afectado. No compartes CPU, memoria ni disco con nadie.

**Portabilidad.** Tu pod se puede mover a otra region geografica si lo necesitas por cumplimiento normativo. Tambien se puede exportar como backup completo.

**Rendimiento predecible.** Sin vecinos ruidosos. Los tiempos de respuesta de tu bandeja dependen solo de tu volumen de mensajes, no del de otros clientes.

**Seguridad reforzada.** Incluso si un atacante compromete un pod, solo accede a los datos de un equipo. Y con el cifrado E2E, ni siquiera eso le daria acceso al contenido de los mensajes.

## El coste del aislamiento

Nada es gratis. Los pods consumen mas recursos que una base de datos compartida. Pero el coste de infraestructura adicional es menor que el coste de una brecha de datos o de un incidente de rendimiento que afecte a todos los clientes a la vez.

Resnia asume ese coste porque creemos que los datos de comunicacion de un equipo merecen el mismo nivel de aislamiento que un servidor dedicado, pero sin el precio de uno.

---

Quieres una bandeja compartida donde tus datos estan realmente aislados? [Registrate en Resnia](https://app.resnia.com/signup) y empieza con tu propio pod dedicado.
