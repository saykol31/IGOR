package remote

import "testing"

// Campo 2026-12-16: el GUID real de poste/maildir lleva
// puntos, comas y =. El fixture «guid-7» pasaba y el
// archivar real se rechazaba entero: sin GUID verificable.
func TestReGUIDFormatoRealPoste(t *testing.T) {
	if !reGUID.MatchString("1797361813.M21872P768294.mail.penabarro.com,S=32009,W=32459") {
		t.Fatal("GUID real de poste rechazado")
	}
	for _, malo := range []string{"", "a b", "a;b", "a$b", "a`b`", "a'b", `a"b`, "a\\b", "a|b", "a&b", "a(b)"} {
		if reGUID.MatchString(malo) {
			t.Fatalf("GUID con metacarácter shell aceptado: %q", malo)
		}
	}
}
