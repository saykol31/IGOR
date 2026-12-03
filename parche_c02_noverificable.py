#!/usr/bin/env python3
# Parche C-02 completo: la cuenta del ingreso gana su tercer
# veredicto, NO VERIFICABLE, y el ingreso presentado queda
# atado a la corrida que lo produjo.
#
# - veredictoCuenta: cuadra / NO cuadra / NO VERIFICABLE.
# - resolverCuenta (decisión pura, con pruebas): la ausencia
#   de evidencia nunca se anuncia como «cuadra».
# - EjecutarIngreso toma la foto previa (el último ingreso
#   del disco ANTES de lanzar la mano) y la corrida la lleva
#   hasta presentarCiclo: si el ingreso leído no es nuevo
#   respecto de la foto, no es de esta corrida y su cuenta no
#   se presenta como tal.
# - presentarCuenta anuncia el tercer título a nivel Actuar.
#
# Uso: python3 parche_c02_noverificable.py [raiz]
# Base: ff987c2 (S-05 completo).
import sys
from pathlib import Path

RAIZ = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent

PARES = {
    "internal/core/ejecutar_ingreso.go": [
        (
            """	// La mano pudo lanzarse por otra vía (a mano, por
	// terminal): si ya corre, esta orden no la pisa.
	if corriendo, err := c.brazo.RecolectorCorriendo(ctx, true); err == nil && corriendo {""",
            """	// La foto previa de la corrida (C-02): el último
	// ingreso que ya estaba en el disco ANTES de lanzar la
	// mano. Al cerrar el ciclo, la cuenta solo se presenta
	// como de esta corrida si el ingreso leído es nuevo
	// respecto de la foto: el de una corrida anterior no se
	// presenta como el suyo.
	previo, previoOK := "", false
	if nombres, err := c.brazo.ListarIngresos(ctx); err == nil {
		previoOK = true
		if len(nombres) > 0 {
			previo = nombres[len(nombres)-1]
		}
	}

	// La mano pudo lanzarse por otra vía (a mano, por
	// terminal): si ya corre, esta orden no la pisa.
	if corriendo, err := c.brazo.RecolectorCorriendo(ctx, true); err == nil && corriendo {""",
        ),
        (
            """	go c.cicloIngreso(ctxCorrida)""",
            """	go c.cicloIngreso(ctxCorrida, previo, previoOK)""",
        ),
        (
            """// cicloIngreso vigila la corrida hasta que la mano para,
// pide el inventario posterior, procesa ambos informes y
// presenta la cuenta con la comprobación.
func (c *Coordinador) cicloIngreso(ctx context.Context) {""",
            """// cicloIngreso vigila la corrida hasta que la mano para,
// pide el inventario posterior, procesa ambos informes y
// presenta la cuenta con la comprobación. previo/previoOK
// son la foto de los ingresos tomada antes de lanzar la
// mano (C-02): atan la cuenta a esta corrida.
func (c *Coordinador) cicloIngreso(ctx context.Context, previo string, previoOK bool) {""",
        ),
        (
            """	_, _ = c.ProcesarInventarios(ctx)
	c.presentarCiclo(ctx)
}""",
            """	_, _ = c.ProcesarInventarios(ctx)
	c.presentarCiclo(ctx, previo, previoOK)
}""",
        ),
        (
            """// presentarCiclo busca el último ingreso y los inventarios
// que lo rodean, y presenta la cuenta con la comprobación:
// el veredicto sale de las manos, no del modelo.
func (c *Coordinador) presentarCiclo(ctx context.Context) {
	nombresIng, err := c.brazo.ListarIngresos(ctx)
	if err != nil || len(nombresIng) == 0 {
		return
	}
	ing, err := c.brazo.LeerIngreso(ctx, nombresIng[len(nombresIng)-1])
	if err != nil {
		return
	}
	detalle := fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
		ing.Subidas, ing.YaEstaban, ing.Fallidas)

	nombresInv, err := c.brazo.ListarInventarios(ctx)
	if err != nil {
		c.presentarCuenta(ing, detalle, true)
		return
	}
	var anterior, posterior *contrato.InventarioFotos
	for _, nombre := range nombresInv {
		inv, err := c.brazo.LeerInventario(ctx, nombre)
		if err != nil {
			continue
		}
		copia := inv
		if inv.Fecha < ing.Fecha {
			anterior = &copia
		}
		if inv.Fecha >= ing.Fecha && posterior == nil {
			posterior = &copia
		}
	}
	if anterior == nil || posterior == nil {
		c.presentarCuenta(ing, detalle, true)
		return
	}
	lineas := fotos.Comprobar(*anterior, *posterior, ing)
	cuadra := true
	for _, l := range lineas {
		if strings.Contains(l, "NO cuadra") {
			cuadra = false
		}
	}
	detalle += ". Comprobación: " + strings.Join(lineas, "; ")
	c.presentarCuenta(ing, detalle, cuadra)
}""",
            """// veredictoCuenta es el resultado de presentar la cuenta
// de un ingreso (C-02): tres desenlaces, y la ausencia de
// evidencia es el suyo propio — nunca un «cuadra» prestado.
type veredictoCuenta int

const (
	cuentaCuadra veredictoCuenta = iota
	cuentaNoCuadra
	cuentaNoVerificable
)

// resolverCuenta decide el veredicto con los hechos del
// ciclo (C-02): si el ingreso no quedó atado a esta corrida
// (problemaEnlace no vacío), si los inventarios no se
// pudieron listar o si falta alguno de los dos que rodean
// al ingreso, la cuenta es NO VERIFICABLE y el motivo lo
// dice; solo con la comprobación delante hay «cuadra» o
// «NO cuadra».
func resolverCuenta(problemaEnlace string, invListados, hayAnterior, hayPosterior bool, lineas []string) (veredictoCuenta, string) {
	switch {
	case problemaEnlace != "":
		return cuentaNoVerificable, problemaEnlace
	case !invListados:
		return cuentaNoVerificable, "no se pudieron listar los inventarios"
	case !hayAnterior && !hayPosterior:
		return cuentaNoVerificable, "faltan los inventarios que rodean al ingreso"
	case !hayAnterior:
		return cuentaNoVerificable, "falta el inventario anterior al ingreso"
	case !hayPosterior:
		return cuentaNoVerificable, "falta el inventario posterior al ingreso"
	}
	for _, l := range lineas {
		if strings.Contains(l, "NO cuadra") {
			return cuentaNoCuadra, ""
		}
	}
	return cuentaCuadra, ""
}

// presentarCiclo lee el último ingreso del disco, comprueba
// que sea el de ESTA corrida contra la foto previa, junta
// los inventarios que lo rodean y presenta la cuenta con su
// veredicto: el veredicto sale de las manos, no del modelo,
// y la evidencia que falta se dice, no se disfraza (C-02).
func (c *Coordinador) presentarCiclo(ctx context.Context, previo string, previoOK bool) {
	nombresIng, err := c.brazo.ListarIngresos(ctx)
	if err != nil || len(nombresIng) == 0 {
		return
	}
	ultimo := nombresIng[len(nombresIng)-1]
	ing, err := c.brazo.LeerIngreso(ctx, ultimo)
	if err != nil {
		return
	}
	detalle := fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
		ing.Subidas, ing.YaEstaban, ing.Fallidas)

	// El enlace con la corrida: sin foto previa, o con el
	// mismo último ingreso que ya estaba, este ingreso no
	// se puede presentar como el de esta corrida.
	problemaEnlace := ""
	switch {
	case !previoOK:
		problemaEnlace = "no se pudo fijar qué ingreso había en el disco antes de la corrida"
	case ultimo == previo:
		problemaEnlace = "la corrida no dejó un ingreso nuevo: el último del disco es de una corrida anterior"
	}

	invListados, hayAnterior, hayPosterior := false, false, false
	var lineas []string
	if problemaEnlace == "" {
		if nombresInv, err := c.brazo.ListarInventarios(ctx); err == nil {
			invListados = true
			var anterior, posterior *contrato.InventarioFotos
			for _, nombre := range nombresInv {
				inv, err := c.brazo.LeerInventario(ctx, nombre)
				if err != nil {
					continue
				}
				copia := inv
				if inv.Fecha < ing.Fecha {
					anterior = &copia
				}
				if inv.Fecha >= ing.Fecha && posterior == nil {
					posterior = &copia
				}
			}
			hayAnterior = anterior != nil
			hayPosterior = posterior != nil
			if hayAnterior && hayPosterior {
				lineas = fotos.Comprobar(*anterior, *posterior, ing)
			}
		}
	}

	veredicto, motivo := resolverCuenta(problemaEnlace, invListados, hayAnterior, hayPosterior, lineas)
	if len(lineas) > 0 {
		detalle += ". Comprobación: " + strings.Join(lineas, "; ")
	} else if motivo != "" {
		detalle += ". Comprobación: NO VERIFICABLE — " + motivo + "."
	}
	c.presentarCuenta(ing, detalle, veredicto)
}""",
        ),
        (
            """func (c *Coordinador) presentarCuenta(ing contrato.IngresoFotos, detalle string, cuadra bool) {
	nivel := monitor.NivelInfo
	titulo := "Ingreso de fotos: la cuenta cuadra"
	if !cuadra {
		nivel = monitor.NivelActuar
		titulo = "Ingreso de fotos: la cuenta NO cuadra"
	}
	c.avisar(monitor.Alerta{Nivel: nivel, Titulo: titulo, Detalle: detalle})
	c.log.Evento("ingreso", titulo+": "+detalle)
}""",
            """func (c *Coordinador) presentarCuenta(ing contrato.IngresoFotos, detalle string, veredicto veredictoCuenta) {
	nivel := monitor.NivelInfo
	titulo := "Ingreso de fotos: la cuenta cuadra"
	switch veredicto {
	case cuentaNoCuadra:
		nivel = monitor.NivelActuar
		titulo = "Ingreso de fotos: la cuenta NO cuadra"
	case cuentaNoVerificable:
		// Nivel Actuar: la cuenta no se pudo comprobar y
		// eso también necesita los ojos de Esequiel (C-02).
		nivel = monitor.NivelActuar
		titulo = "Ingreso de fotos: la cuenta NO VERIFICABLE"
	}
	c.avisar(monitor.Alerta{Nivel: nivel, Titulo: titulo, Detalle: detalle})
	c.log.Evento("ingreso", titulo+": "+detalle)
}""",
        ),
    ],
    "internal/core/ejecutar_ingreso_test.go": [
        (
            """// C-03: sin corrida en curso no hay nada que cancelar.
func TestCancelarIngresoSinCorrida(t *testing.T) {
	c := &Coordinador{}
	if c.CancelarIngreso() {
		t.Fatal("sin corrida, cancelar debe decir que no")
	}
}""",
            """// C-03: sin corrida en curso no hay nada que cancelar.
func TestCancelarIngresoSinCorrida(t *testing.T) {
	c := &Coordinador{}
	if c.CancelarIngreso() {
		t.Fatal("sin corrida, cancelar debe decir que no")
	}
}

// C-02: la ausencia de evidencia es NO VERIFICABLE, nunca
// un «cuadra» prestado; el «cuadra» y el «NO cuadra» solo
// salen con la comprobación delante.
func TestResolverCuenta(t *testing.T) {
	casos := []struct {
		nombre    string
		enlace    string
		listados  bool
		anterior  bool
		posterior bool
		lineas    []string
		esperado  veredictoCuenta
	}{
		{"sin enlace con la corrida", "la corrida no dejó un ingreso nuevo", true, true, true, nil, cuentaNoVerificable},
		{"inventarios no listados", "", false, false, false, nil, cuentaNoVerificable},
		{"faltan los dos inventarios", "", true, false, false, nil, cuentaNoVerificable},
		{"falta el anterior", "", true, false, true, nil, cuentaNoVerificable},
		{"falta el posterior", "", true, true, false, nil, cuentaNoVerificable},
		{"comprobación limpia", "", true, true, true, []string{"registradas: cuadra"}, cuentaCuadra},
		{"comprobación con un NO", "", true, true, true, []string{"registradas: NO cuadra"}, cuentaNoCuadra},
	}
	for _, c := range casos {
		v, motivo := resolverCuenta(c.enlace, c.listados, c.anterior, c.posterior, c.lineas)
		if v != c.esperado {
			t.Fatalf("%s: veredicto %d, se esperaba %d", c.nombre, v, c.esperado)
		}
		if c.esperado == cuentaNoVerificable && motivo == "" {
			t.Fatalf("%s: NO VERIFICABLE sin motivo", c.nombre)
		}
	}
}""",
        ),
    ],
}

fallos = 0
for rel, pares in PARES.items():
    p = RAIZ / rel
    datos = p.read_bytes()
    crlf = b"\r\n" in datos
    texto = datos.decode("utf-8").replace("\r\n", "\n")
    for viejo, nuevo in pares:
        n = texto.count(viejo)
        if n != 1:
            print(f"FALLO {rel}: ancla encontrada {n} veces:\n---\n{viejo[:160]}...\n---")
            fallos += 1
            continue
        texto = texto.replace(viejo, nuevo, 1)
    if crlf:
        texto = texto.replace("\n", "\r\n")
    p.write_bytes(texto.encode("utf-8"))
    print(f"OK {rel}: {len(pares)} pares")

if fallos:
    print(f"\n{fallos} anclas fallaron: NO se escribió nada válido en esos archivos; revisa antes de compilar.")
    sys.exit(1)
print("\nParche aplicado. Compila y corre la suite antes de commitear.")
