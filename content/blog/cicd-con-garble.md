---
title: CI/CD con garble — ofuscar binarios Go para produccion
date: 2027-02-06
description: Usamos garble para ofuscar los binarios de Resnia antes de desplegarlos. Asi funciona nuestro pipeline de CI/CD.
tags: engineering, tecnico
---

## Por que ofuscar un binario

Go compila a un binario estatico, pero ese binario contiene informacion util para quien quiera hacer ingenieria inversa: nombres de funciones, rutas de archivos del sistema de desarrollo, estructuras de datos, y strings literales. Con herramientas como `go tool objdump` o un descompilador basico, se puede reconstruir buena parte de la logica.

Para un producto SaaS como Resnia, donde la seguridad es parte central de la propuesta de valor, eso no es aceptable. Nuestros binarios de produccion pasan por garble antes de llegar al servidor.

## Que es garble

Garble es un wrapper alrededor del compilador de Go que ofusca el codigo durante la compilacion. No modifica tu codigo fuente. Intercepta el proceso de build y transforma nombres de paquetes, funciones, variables y tipos en identificadores aleatorios. Tambien puede ofuscar strings literales.

La instalacion es directa:

```bash
go install mvdan.cc/garble@latest
```

Y el uso basico reemplaza `go build` por `garble build`:

```bash
garble -literals build -o resnia ./cmd/server
```

El flag `-literals` ofusca tambien las cadenas de texto, que es donde suele estar la informacion mas util para un atacante: URLs internas, mensajes de error descriptivos, nombres de tablas de base de datos.

## Nuestro pipeline

El pipeline de deploy de Resnia sigue estos pasos:

1. **Push a main.** Todo merge a la rama principal dispara el proceso.
2. **Tests.** Se ejecuta la suite completa de tests con `go test`.
3. **Build con garble.** El binario se compila ofuscado con `-literals`.
4. **Copia al servidor.** El binario se transfiere por SCP al VPS de produccion.
5. **Reinicio del servicio.** Systemd reinicia el servicio con el nuevo binario.

```bash
garble -literals build -o resnia ./cmd/server
scp resnia deploy@servidor:/opt/resnia/resnia-new
ssh deploy@servidor 'mv /opt/resnia/resnia-new /opt/resnia/resnia && systemctl restart resnia'
```

Todo el proceso tarda menos de un minuto. Sin Docker, sin orquestadores, sin registries de imagenes.

## Lo que garble cambia y lo que no

Garble transforma los nombres internos del binario, pero no afecta al comportamiento del programa. Las APIs siguen respondiendo igual, los logs siguen funcionando, el rendimiento es practicamente identico.

Lo que si cambia:

- **Stack traces.** Los nombres de funciones en los panics seran ilegibles. Para depurar produccion usamos logs estructurados, no stack traces.
- **Tiempo de build.** Garble anade unos segundos al proceso de compilacion. Irrelevante en un pipeline automatizado.
- **Profiling.** Las herramientas de profiling de Go muestran nombres ofuscados. Perfilamos en desarrollo, no en produccion.

## El equilibrio

La ofuscacion no es seguridad absoluta. Un atacante determinado con suficiente tiempo puede desofuscar un binario. Pero eleva significativamente la barrera de entrada, y combinada con otras medidas de seguridad como el cifrado extremo a extremo de Resnia, forma parte de una estrategia de defensa en profundidad.

La seguridad no es un interruptor que se enciende o se apaga. Es una suma de decisiones que hacen que atacar sea mas caro que el beneficio.

Puedes ver el resultado de estas decisiones en [resnia.com](https://resnia.com), y probar Resnia gratis en [app.resnia.com](https://app.resnia.com/signup).
