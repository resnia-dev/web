---
title: Por que elegimos Go para construir Resnia
date: 2027-01-31
description: Go nos da rendimiento, simplicidad y deploys de un solo binario. Asi es como construimos Resnia.
tags: engineering, tecnico
---

## La decision que define todo lo demas

Elegir lenguaje de programacion no es solo una cuestion tecnica. Define como despliegas, como escala tu equipo, como depuras a las tres de la manana, y cuanto cuesta mantener el sistema a largo plazo. Para Resnia elegimos Go, y despues de meses en produccion seguimos convencidos de que fue la decision correcta.

## Rendimiento sin complejidad

Go es un lenguaje compilado con recolector de basura. Eso significa que tienes rendimiento cercano a C sin gestionar memoria manualmente. Para una shared inbox que procesa miles de mensajes por segundo entre multiples canales, eso importa.

Las goroutines y los channels de Go hacen que la concurrencia sea natural. Manejar conexiones simultaneas de email, WhatsApp y websockets no requiere frameworks pesados ni patrones complicados. El modelo de concurrencia esta en el lenguaje, no en una libreria externa.

## Un binario, un deploy

Este es probablemente el punto que mas impacto tiene en nuestro dia a dia. Go compila a un unico binario estatico. No hay dependencias de runtime, no hay contenedores obligatorios, no hay gestores de paquetes en produccion.

Nuestro pipeline de deploy es simple: compilar, copiar el binario al servidor, reiniciar el servicio. Sin imagenes Docker de 500MB, sin node_modules, sin JVM. Un binario de menos de 20MB que arranca en milisegundos.

Eso tambien simplifica la seguridad. Menos dependencias significa menos superficie de ataque. No hay cadena de suministro de paquetes npm que auditar cada semana.

## La libreria estandar hace el trabajo

Go tiene una libreria estandar excepcionalmente completa. HTTP servers, JSON, criptografia, testing, todo viene incluido. Para Resnia usamos la libreria estandar para casi todo: el servidor HTTP, el manejo de TLS, la serializacion de datos.

Eso reduce la deuda tecnica. No dependemos de frameworks que cambian de API cada seis meses. El codigo que escribimos hoy funciona con la siguiente version de Go sin cambios.

## Simplicidad como principio

Go es un lenguaje deliberadamente simple. No tiene generics complejos, no tiene herencia, no tiene excepciones. Eso obliga a escribir codigo explicito y legible. Cualquier desarrollador que se incorpore al equipo puede leer el codigo base en un dia.

Para un producto como Resnia, donde la fiabilidad es critica porque la gente depende de el para su comunicacion diaria, preferimos codigo aburrido que funciona a codigo elegante que sorprende.

## El resultado

Go nos permite mover rapido sin sacrificar estabilidad. Compilamos, desplegamos y volvemos a lo que importa: construir un producto que resuelva problemas reales de comunicacion en equipos.

Si quieres ver el resultado, puedes probar Resnia gratis en [app.resnia.com](https://app.resnia.com/signup).
