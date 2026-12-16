package remote

import "testing"

// R-6: el pulso de servicios de la Legion se interpreta desde la
// salida cruda: unidades systemd en las dos primeras líneas y
// los contenedores detrás.
func TestInterpretarServicios(t *testing.T) {
	sanos := interpretarServicios("UNIDAD|docker|active\nUNIDAD|smbd|active\njellyfin|running\nposte|running\nllama|running\nimmich_server|running\nimmich_postgres|running\nimmich_machine_learning|running\nimmich_redis|running\nqbittorrent|running\ngluetun|running\nllama|running\nnwaku-casa|running\nSHARE|global\nSHARE|G-DRIVE\nENGINE|29.10.1|10|10|0\nHEALTH|healthy\nMAIL|220 mail.penabarro.com ESMTP Haraka ready\nIMMICH|/immich_server|healthy\nIMMICH|/immich_postgres|healthy\nIMMICH|/immich_machine_learning|healthy\nIMMICH|/immich_redis|healthy\nPING|{\"res\":\"pong\"}\nVPN|healthy\nTUNEL|95.173.217.40\nPANEL|200\nLLAMA|healthy\nCEREBRO|{\"status\":\"ok\"}\nMODELO|Qwen3-4B-Instruct-2507-Q4_K_M.gguf\nWAKU|{\"nodeHealth\":\"Ready\"}\nINFO|tcp/60000\nAPT|0|0\n")
	if sanos[0].Estado != "activo" || sanos[1].Estado != "activo" || sanos[2].Estado != "activo" {
		t.Fatalf("todo activo: %+v", sanos)
	}
	if len(sanos) != 9 || sanos[3].Nombre != "jellyfin" || sanos[3].Estado != "activo" {
		t.Fatalf("el brazo también lee el contenedor de jellyfin: %+v", sanos)
	}
	caidos := interpretarServicios("UNIDAD|docker|active\nUNIDAD|smbd|inactive\nposte|exited\n")
	if caidos[1].Estado != "caido" || caidos[2].Estado != "caido" {
		t.Fatalf("samba y poste caídos: %+v", caidos)
	}
	sinPoste := interpretarServicios("UNIDAD|docker|active\nUNIDAD|smbd|active\n")
	if sinPoste[2].Estado != "desconocido" {
		t.Fatalf("sin contenedor poste: desconocido: %+v", sinPoste[2])
	}
	if sinPoste[3].Estado != "desconocido" {
		t.Fatalf("sin contenedor jellyfin: desconocido: %+v", sinPoste[3])
	}
	jellyfinCaido := interpretarServicios("UNIDAD|docker|active\nUNIDAD|smbd|active\njellyfin|exited\nposte|running\n")
	if jellyfinCaido[3].Estado != "caido" {
		t.Fatalf("jellyfin parado es caído: %+v", jellyfinCaido[3])
	}
}
