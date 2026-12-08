---
title: Construir una web sin frameworks de JavaScript
date: 2027-02-02
description: En Resnia usamos Go templates y vanilla JS en lugar de React o Vue. Explicamos por que y como funciona.
tags: engineering, tecnico
---

## La pregunta que nadie hace

Cuando empiezas un proyecto web, lo primero que aparece en la conversacion es que framework de JavaScript usar. React, Vue, Svelte, Next, Nuxt, Astro. La lista crece cada ano. Pero hay una pregunta mas basica que casi nadie hace: necesitas un framework?

Para la web publica de Resnia, la respuesta fue no.

## Que problema resuelve un framework

Los frameworks de JavaScript resuelven un problema concreto: gestionar estado complejo en interfaces interactivas. Si tu aplicacion tiene docenas de componentes que reaccionan a datos en tiempo real, un framework te ahorra mucho trabajo.

Pero una web corporativa, un blog, una landing page o una pagina de documentacion no tienen ese problema. Son paginas que renderizan contenido y tienen interacciones minimas. Usar React para eso es como usar un camion para ir a comprar pan.

## Go templates como motor de renderizado

Resnia esta escrito en Go, asi que el servidor ya esta ahi. Go incluye un sistema de templates potente en su libreria estandar con `html/template`. Soporta herencia de layouts, parciales, funciones personalizadas, y escapa HTML automaticamente para prevenir XSS.

Nuestro flujo es simple:

1. El servidor recibe la peticion.
2. Carga los datos necesarios.
3. Renderiza el template con esos datos.
4. Devuelve HTML completo al navegador.

No hay paso de build. No hay hidratacion. No hay bundle de 300KB que el navegador tiene que descargar y ejecutar antes de mostrar contenido. El HTML llega listo.

## Vanilla JS donde hace falta

Eso no significa que no usemos JavaScript. Lo usamos donde anade valor real: un menu responsive, una animacion de scroll, validacion de formularios en cliente. Pero son scripts pequenos, especificos, que no necesitan ni bundler ni transpiler.

Un ejemplo tipico:

```javascript
document.querySelector('.menu-toggle').addEventListener('click', function() {
  document.querySelector('.nav').classList.toggle('open');
});
```

Eso son tres lineas. No necesita React, no necesita un estado global, no necesita un virtual DOM.

## Las ventajas concretas

- **Tiempo de carga.** Sin bundle de JS, la pagina carga en milisegundos. El HTML viene completo del servidor.
- **SEO nativo.** No hay que configurar server-side rendering porque ya es server-side rendering.
- **Mantenimiento.** No hay dependencias de npm que actualizar, no hay breaking changes de frameworks, no hay migraciones de version.
- **Seguridad.** Menos dependencias, menos superficie de ataque. Zero node_modules.

## Cuando si necesitas un framework

Si construyes una aplicacion interactiva compleja, un dashboard con datos en tiempo real, o una SPA con routing en cliente, un framework tiene sentido. De hecho, la app interna de Resnia usa tecnologias mas sofisticadas donde la interactividad lo justifica.

La clave es elegir la herramienta correcta para cada problema, no la herramienta de moda para todos los problemas.

Puedes ver el resultado en [resnia.com](https://resnia.com), y si quieres probar el producto, registrate gratis en [app.resnia.com](https://app.resnia.com/signup).
