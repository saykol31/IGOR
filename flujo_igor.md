# Flujo de Igor — versión corregida (2026-11-27)

## Flujo 1: cuando tú llamas a Igor

| Paso | Componente | Acción |
|------|-----------|--------|
| 1 | Teléfono | Envía la solicitud |
| 2 | WireGuard | Transporta la comunicación por el túnel privado (autentica el dispositivo) |
| 3 | API | Recibe y autentica la petición |
| 4 | Igor | Interpreta la intención |
| 5 | Puerta | Verifica el permiso: si la herramienta es destructiva, sin autorización no se ejecuta |
| 6 | Herramienta | Consulta los discos y obtiene información |
| 7 | Memoria | Registra la operación si corresponde |
| 8 | Igor | Analiza el resultado |
| 9 | API | Devuelve la respuesta |
| 10 | Teléfono | Presenta el resultado |

## Flujo 2: cuando Igor te llama a ti

| Paso | Componente | Acción |
|------|-----------|--------|
| 1 | Vigilancia | Una goroutine detecta un evento (disco llenándose, servicio caído) |
| 2 | Igor | Analiza el evento y decide si merece aviso |
| 3 | Memoria | Registra el evento |
| 4 | API | Envía el aviso por el túnel |
| 5 | Teléfono | Presenta el aviso |

Notas: hay dos autenticaciones distintas — WireGuard autentica el dispositivo (una llave por aparato) y la API autentica la petición. La puerta del paso 5 no se nota en las consultas de solo lectura, pero está siempre entre la intención y la ejecución.
