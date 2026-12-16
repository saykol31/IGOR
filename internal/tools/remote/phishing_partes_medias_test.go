package remote

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Medias repasada (2026-12-15): marca compuesta con espacios
// y coletillas no se marcaba («Bank of America Security»
// con dominio ajeno), y el dominio regional oficial
// (amazon.es) daba falso positivo.
func TestPhishingMarcaCompuestaConColetillas(t *testing.T) {
	casos := []struct {
		de       string
		phishing bool
	}{
		// El caso del hallazgo, literal.
		{`"Bank of America Security" <avisos@evil.example>`, true},
		// Marca compuesta + más de una coletilla, o coletilla
		// delante: la marca sigue reclamada en el nombre.
		{`"Bank of America Security Team" <avisos@evil.example>`, true},
		{`"Security Team Bank of America" <avisos@evil.example>`, true},
		{`"Wells Fargo Security Team" <avisos@evil.example>`, true},
		{`"Social Security Administration" <avisos@evil.example>`, true},
		{`"Interactive Brokers Account Team" <avisos@evil.example>`, true},
		{`"Smart Meter Texas Notice Team" <avisos@evil.example>`, true},
		// Las mismas marcas desde su dominio: no se marca.
		{`"Bank of America Security Team" <avisos@bankofamerica.com>`, false},
		{`"Bank of America Security" <avisos@alerts.bankofamerica.com>`, false},
		{`"Social Security Administration" <avisos@ssa.gov>`, false},
		{`"Wells Fargo" <avisos@wellsfargo.com>`, false},
		// Palabras sueltas de la marca, sin la marca entera:
		// no reclama nada, no se marca.
		{`"America Bank" <avisos@evil.example>`, false},
		{`"Bank America" <avisos@evil.example>`, false},
		{`"Fargo Wells" <avisos@evil.example>`, false},
		{`"Wells" <avisos@evil.example>`, false},
	}
	for _, c := range casos {
		motivo := detectarPhishing(c.de, dominioDeFrom(c.de))
		if (motivo != "") != c.phishing {
			t.Errorf("%s: phishing=%v motivo=%q", c.de, c.phishing, motivo)
		}
	}
}

func TestPhishingDominiosRegionalesOficiales(t *testing.T) {
	casos := []struct {
		de       string
		phishing bool
	}{
		// Regionales oficiales de la tabla: no falso positivo.
		{`"Amazon" <avisos@amazon.es>`, false},
		{`"Amazon" <avisos@amazon.com.mx>`, false},
		{`"Amazon" <avisos@amazon.ca>`, false},
		{`"Amazon" <avisos@amazon.co.uk>`, false},
		{`"Amazon" <avisos@amazon.de>`, false},
		{`"Amazon" <avisos@correo.amazon.es>`, false},
		{`"eBay" <avisos@ebay.es>`, false},
		{`"Google" <avisos@google.es>`, false},
		{`"Google" <avisos@google.com.mx>`, false},
		{`"Walmart" <avisos@walmart.com.mx>`, false},
		{`"Best Buy" <avisos@bestbuy.ca>`, false},
		{`"Newegg" <avisos@newegg.ca>`, false},
		// Parecidos que NO son la marca: se marca.
		{`"Amazon" <avisos@amazon.xyz>`, true},
		{`"Amazon" <avisos@amazon.top>`, true},
		{`"Amazon" <avisos@amazon.es.evil.example>`, true},
		{`"Amazon" <avisos@evilamazon.es>`, true},
		{`"Amazon" <avisos@amazon-com.mx>`, true},
		// target.com.au no es el Target de EE. UU. (otra
		// empresa): no entra en la tabla regional.
		{`"Target" <avisos@target.com.au>`, true},
		// Marca sin dominio regional en la tabla: un ccTLD
		// con su nombre no concuerda por sí solo.
		{`"Robinhood" <avisos@robinhood.es>`, true},
	}
	for _, c := range casos {
		motivo := detectarPhishing(c.de, dominioDeFrom(c.de))
		if (motivo != "") != c.phishing {
			t.Errorf("%s: phishing=%v motivo=%q", c.de, c.phishing, motivo)
		}
	}
}

// Medias repasada (2026-12-15): la lectura de partes seguía
// un symlink que salía del directorio de partes.
func TestPartesSymlinkFueraSeRechaza(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	fuera := t.TempDir()
	censo := `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion","interfaz":"enp8s0","red":"192.168.1.0/24","propia":"192.168.1.72"}`
	if err := os.WriteFile(filepath.Join(fuera, "censo-20261215-101415.json"), []byte(censo), 0o644); err != nil {
		t.Fatal(err)
	}
	// Symlink absoluto que sale del directorio de partes.
	if err := os.Symlink(filepath.Join(fuera, "censo-20261215-101415.json"),
		filepath.Join(dir, "censo-20261215-101415.json")); err != nil {
		t.Fatal(err)
	}
	b := &Brazo{Local: true, DirInstantaneas: dir}
	if v, err := b.LeerCenso(ctx, "censo-20261215-101415.json"); err == nil {
		t.Fatalf("symlink fuera leído: %+v", v)
	}
	// Symlink relativo que sale (../) en el parte vigente.
	vigente := `{"fecha":"2026-12-15T10:14:15Z","maquina":"legion"}`
	if err := os.WriteFile(filepath.Join(fuera, NombreServiciosVigente), []byte(vigente), 0o644); err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(dir, filepath.Join(fuera, NombreServiciosVigente))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(rel, filepath.Join(dir, NombreServiciosVigente)); err != nil {
		t.Fatal(err)
	}
	if v, err := b.LeerServiciosVigente(ctx); err == nil {
		t.Fatalf("vigente symlink fuera leído: %+v", v)
	}
	// Symlink que apunta DENTRO del directorio: se lee.
	if err := os.WriteFile(filepath.Join(dir, "censo-20261215-101416.json"), []byte(censo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("censo-20261215-101416.json",
		filepath.Join(dir, "censo-20261215-101417.json")); err != nil {
		t.Fatal(err)
	}
	if v, err := b.LeerCenso(ctx, "censo-20261215-101417.json"); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Fatalf("symlink dentro debe leerse: %+v %v", v, err)
	}
	// El directorio de partes mismo como symlink: se lee.
	enlaceDir := filepath.Join(t.TempDir(), "partes")
	if err := os.Symlink(dir, enlaceDir); err != nil {
		t.Fatal(err)
	}
	b2 := &Brazo{Local: true, DirInstantaneas: enlaceDir}
	if v, err := b2.LeerCenso(ctx, "censo-20261215-101416.json"); err != nil || v.Fecha != "2026-12-15T10:14:15Z" {
		t.Fatalf("directorio symlink debe leerse: %+v %v", v, err)
	}
}

// El comando remoto de lectura también cerca: resuelto el
// symlink, fuera del directorio no se lee. Se prueba el
// comando mismo en un shell local.
func TestComandoLeerParteRemotoCercaSymlink(t *testing.T) {
	dir := t.TempDir()
	fuera := t.TempDir()
	if err := os.WriteFile(filepath.Join(fuera, "secreto.json"), []byte("FUERA"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "censo-20261215-101416.json"), []byte("DENTRO"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fuera, "secreto.json"),
		filepath.Join(dir, "censo-20261215-101415.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("censo-20261215-101416.json",
		filepath.Join(dir, "censo-20261215-101417.json")); err != nil {
		t.Fatal(err)
	}
	salida, err := exec.Command("sh", "-c",
		comandoLeerParte(dir, "censo-20261215-101415.json")).CombinedOutput()
	if err == nil || strings.Contains(string(salida), "FUERA") {
		t.Fatalf("remoto leyó fuera: err=%v salida=%q", err, salida)
	}
	salida, err = exec.Command("sh", "-c",
		comandoLeerParte(dir, "censo-20261215-101417.json")).CombinedOutput()
	if err != nil || string(salida) != "DENTRO" {
		t.Fatalf("remoto dentro: err=%v salida=%q", err, salida)
	}
	salida, err = exec.Command("sh", "-c",
		comandoLeerParte(dir, "censo-20261215-101416.json")).CombinedOutput()
	if err != nil || string(salida) != "DENTRO" {
		t.Fatalf("remoto normal: err=%v salida=%q", err, salida)
	}
}
