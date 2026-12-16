package contrato

// VersionContrato es la versión vigente del formato de los
// partes que el recolector escribe e Igor lee (instantánea,
// censo, inventarios, ingreso, servicios). Cada tipo lleva el
// campo «version» y Validar lo juzga:
//
//   - 0: parte viejo, de antes del campo. Se sigue leyendo.
//   - VersionContrato: el formato que este código conoce.
//   - mayor o negativa: rechazo. Puede haber cambiado el
//     significado de un campo y adivinar sería inventar.
//
// Compatibilidad hacia adelante (bajas familia 3, 2026-12-15):
// un campo ADITIVO nuevo del recolector no sube la versión y
// el lector de partes lo ignora (leerParte, sin
// DisallowUnknownFields); quitar un campo, cambiarle el tipo
// o el significado sí sube la versión, y el lector anterior
// lo rechaza por Validar en vez de malinterpretarlo. La
// validación estricta queda donde importa: versión, tipos,
// cuentas, rangos, cotas y basura tras el cierre JSON; y en
// la API, entrada externa, los campos desconocidos siguen
// rechazándose (decodificar).
//
// Orden de despliegue: primero Igor (lector tolerante),
// después el recolector emitiendo «version» o campos nuevos.
// Un Igor anterior a este arreglo, con DisallowUnknownFields,
// rechaza cualquier campo nuevo — eso no se arregla hacia
// atrás. Por eso el productor fija Version: VersionContrato
// solo cuando el lector desplegado ya lo conoce.
const VersionContrato = 1
