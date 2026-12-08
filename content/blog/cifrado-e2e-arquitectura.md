---
title: "Como funciona el cifrado extremo a extremo en una bandeja compartida"
date: 2027-02-08
description: "Explicamos la arquitectura de cifrado E2E de Resnia y por que es posible tener una shared inbox segura sin sacrificar la colaboracion en equipo."
tags: [engineering, seguridad]
---

Cuando hablamos de bandejas de entrada compartidas, la seguridad suele quedar en segundo plano. La mayoria de herramientas del mercado almacenan los mensajes en texto plano en sus servidores. Si alguien accede a esos servidores, accede a todas las conversaciones de todos los clientes.

En Resnia disenamos la arquitectura desde cero para que eso no sea posible.

## Que significa cifrado extremo a extremo en una shared inbox

El cifrado E2E garantiza que solo los miembros del equipo con acceso autorizado pueden leer los mensajes. Ni siquiera Resnia como proveedor puede descifrar el contenido. Esto es habitual en apps de mensajeria personal, pero muy raro en herramientas de equipo.

El reto tecnico es mayor en una shared inbox porque multiples personas necesitan acceder al mismo mensaje. Veamos como lo resolvemos.

## La arquitectura de claves de Resnia

Cada equipo en Resnia tiene una clave simetrica de grupo. Esta clave se genera en el navegador del administrador cuando crea el equipo y nunca viaja en texto plano al servidor.

Cuando un nuevo miembro se une, el administrador cifra la clave de grupo con la clave publica del nuevo miembro y se la envia. El servidor solo ve datos cifrados en transito.

Los mensajes entrantes se cifran con la clave de grupo antes de almacenarse. Los mensajes salientes se descifran en el navegador del usuario, se componen, y se envian cifrados al destinatario.

## Que pasa con las busquedas

Una objecion comun al cifrado E2E es que impide buscar en el servidor. Es cierto: si el servidor no puede leer los mensajes, no puede indexarlos.

Resnia resuelve esto con un indice cifrado del lado del cliente. Cada mensaje se indexa localmente y el indice se sincroniza cifrado. Las busquedas se ejecutan contra ese indice en el navegador. Es mas lento que una busqueda en servidor, pero mantiene la privacidad intacta.

## Rotacion de claves

Cuando un miembro deja el equipo, la clave de grupo se rota automaticamente. Los mensajes antiguos permanecen cifrados con la clave anterior (a la que el ex-miembro ya tenia acceso), pero los nuevos mensajes usan una clave que el ex-miembro no posee.

## Por que importa para tu equipo

Si gestionas comunicaciones con clientes que contienen datos personales, medicos, financieros o legales, el cifrado E2E no es un lujo. Es la unica forma de garantizar que un fallo de seguridad en el proveedor no exponga la informacion de tus clientes.

No tienes que elegir entre colaboracion y seguridad. Resnia demuestra que se puede tener ambas.

---

Prueba una bandeja compartida con cifrado real. [Crea tu cuenta en Resnia](https://app.resnia.com/signup) y protege las comunicaciones de tu equipo desde el primer dia.
