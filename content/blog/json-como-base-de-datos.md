---
title: Usar JSON como base de datos — cuando funciona y cuando no
date: 2027-02-04
description: Los archivos JSON pueden ser una base de datos viable en ciertos escenarios. Analizamos cuando tiene sentido y donde esta el limite.
tags: engineering, tecnico
---

## La base de datos mas simple del mundo

Un archivo JSON en disco es, tecnicamente, una base de datos. Tiene estructura, persiste datos, y cualquier lenguaje puede leerlo y escribirlo. No necesita servidor, no necesita configuracion, no necesita driver. Solo un archivo.

En Resnia hemos usado JSON como almacenamiento en partes del sistema donde tiene sentido. No como reemplazo de PostgreSQL, sino como complemento para casos concretos. Esta es nuestra experiencia.

## Cuando funciona

JSON como base de datos funciona bien en escenarios con estas caracteristicas:

- **Volumen bajo.** Decenas o cientos de registros, no miles ni millones.
- **Lectura frecuente, escritura ocasional.** Configuraciones, templates, listas de referencia.
- **Un solo proceso escribe.** No hay concurrencia de escritura que gestionar.
- **La estructura es simple.** Un nivel o dos de anidacion, no grafos complejos.

Ejemplos reales donde usamos JSON: configuracion de servicios, definiciones de planes de precio, templates de email, y datos de referencia que cambian poco.

La ventaja principal es la simplicidad operativa. No hay servidor de base de datos que mantener, no hay migraciones, no hay conexiones que gestionar. El archivo esta ahi, lo lees, lo escribes, y funciona.

## Donde esta el limite

El problema aparece cuando cruzas alguno de estos umbrales:

- **Concurrencia de escritura.** Dos procesos escribiendo el mismo archivo JSON al mismo tiempo corrompen datos. No hay transacciones, no hay locks atomicos, no hay rollback.
- **Volumen.** Leer un archivo de 100MB en memoria para buscar un registro no es viable. Las bases de datos usan indices por algo.
- **Consultas complejas.** Filtrar, ordenar, agrupar, hacer joins. JSON no tiene lenguaje de consulta. Puedes implementarlo en codigo, pero estas reinventando una base de datos.
- **Integridad referencial.** No hay foreign keys, no hay constraints, no hay validacion a nivel de almacenamiento.

## El patron que usamos

Para los casos donde JSON tiene sentido, seguimos un patron simple:

1. **Leer todo en memoria al arrancar.** El archivo se carga una vez.
2. **Operar sobre la estructura en memoria.** Las lecturas son instantaneas.
3. **Escribir atomicamente.** Escribir a un archivo temporal y renombrar. El rename en sistemas POSIX es atomico, asi que nunca tienes un archivo a medio escribir.
4. **Un solo writer.** Si multiples goroutines necesitan escribir, se serializa con un mutex.

```go
func save(path string, data interface{}) error {
    tmp := path + ".tmp"
    f, _ := os.Create(tmp)
    json.NewEncoder(f).Encode(data)
    f.Close()
    return os.Rename(tmp, path)
}
```

## La regla practica

Si puedes cargar todos los datos en memoria y solo un proceso escribe, JSON funciona. Si necesitas concurrencia, consultas complejas o volumen, usa una base de datos real.

No hay vergüenza en usar la herramienta simple cuando el problema es simple.

Si quieres ver como aplicamos estas decisiones en un producto real, prueba Resnia gratis en [app.resnia.com](https://app.resnia.com/signup).
