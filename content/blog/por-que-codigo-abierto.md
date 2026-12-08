---
title: Por que publicamos el codigo fuente de resnia.com
date: 2026-12-04
description: Hemos hecho publico el repositorio del sitio web de Resnia. Explicamos por que, que significa y que no significa para el resto de la plataforma.
tags: engineering, open-source
---

El repositorio del sitio web de Resnia es publico en GitHub. Puedes ver todo el codigo que genera esta pagina, el blog que estas leyendo, el foro y el sistema de comentarios.

## Que es publico

El servicio web (`resnia-dev/web`) incluye:

- La landing page de resnia.com
- El blog con sistema de comentarios
- El foro comunitario
- El changelog
- El feed RSS
- Las paginas legales (privacidad y terminos)

Todo escrito en Go con templates HTML. Sin frameworks JavaScript, sin dependencias de terceros para el frontend, sin telemetria.

## Que no es publico

La plataforma en si — la API, la app, el sistema de mensajeria, el cifrado, los pods multitenancy — sigue siendo privada. Publicar el sitio web no compromete la seguridad de la plataforma porque no comparten codigo ni secretos.

## Por que lo hacemos

### Transparencia

Si dices que respetas la privacidad, tu codigo deberia demostrarlo. El sitio web no tiene trackers, no carga scripts de terceros, no envia datos a nadie. Cualquiera puede verificarlo.

### Confianza

Un SaaS que esconde hasta su pagina de marketing genera menos confianza que uno que la ensena. Es un primer paso hacia la verificabilidad de lo que decimos.

### Contribuciones

Si alguien encuentra un error en un post, puede abrir un PR directamente. Si alguien quiere traducir contenido, el flujo ya existe. No necesitamos un CMS ni un equipo de contenido para aceptar mejoras.

### Referencia tecnica

El repositorio es un ejemplo funcional de como construir un sitio web con Go puro: templates embebidas, markdown con frontmatter, JSON como almacenamiento, CI/CD con GitHub Actions y despliegue automatico.

## Lo que no significa

Publicar el sitio web no convierte a Resnia en open source. La plataforma es software propietario. Esta decision es sobre transparencia del sitio publico, no sobre el modelo de negocio.

El repositorio esta en [github.com/resnia-dev/web](https://github.com/resnia-dev/web).
