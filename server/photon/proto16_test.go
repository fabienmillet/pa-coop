package photon

import (
	"runtime"
	"testing"
)

// Un compteur hostile ne doit pas déclencher une énorme allocation : le
// compte déclaré est validé contre les octets réellement présents dans la frame.
func TestDecodeHostileInt32ArrayCount(t *testing.T) {
	// Compteur déclaré 2^26 (256 Mo pour un int32[]) alors que 4 octets
	// seulement sont présents : une frame de 13 octets ne doit pouvoir
	// réclamer ni 256 Mo ni plus.
	body := []byte{253, 0, 1, 100, 'n', 0x04, 0x00, 0x00, 0x00, 0, 0, 0, 1}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := DecodeBody(MsgOpRequest, body)
	runtime.ReadMemStats(&after)
	if err == nil {
		t.Fatal("un compteur plus grand que les octets présents doit être refusé")
	}
	if grew := int64(after.TotalAlloc) - int64(before.TotalAlloc); grew > 1<<20 {
		t.Fatalf(
			"%d octets alloués pour une frame de %d octets : le compteur doit être validé avant allocation",
			grew, len(body),
		)
	}
}

// Un tableau int32 valide se décode toujours correctement (compatibilité fil).
func TestDecodeInt32Array(t *testing.T) {
	body := []byte{253, 0, 1, 100, 'n', 0, 0, 0, 3, 0, 0, 0, 1, 0, 0, 0, 2, 0xff, 0xff, 0xff, 0xff}
	m, err := DecodeBody(MsgOpRequest, body)
	if err != nil {
		t.Fatalf("décodage d'un tableau valide : %v", err)
	}
	v, ok := m.Params.Get(100)
	if !ok {
		t.Fatal("paramètre 100 absent")
	}
	a, ok := v.([]int32)
	if !ok {
		t.Fatalf("type inattendu %T", v)
	}
	if len(a) != 3 || a[0] != 1 || a[1] != 2 || a[2] != -1 {
		t.Fatalf("valeurs inattendues %v", a)
	}
}
