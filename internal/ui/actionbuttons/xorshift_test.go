package actionbuttons

import (
	"reflect"
	"testing"
)

func TestXorshiftDeterministicAndRange(t *testing.T) {
	a := newXorshift(42)
	b := newXorshift(42)
	for i := 0; i < 1000; i++ {
		va, vb := a.nextUint64(), b.nextUint64()
		if va != vb {
			t.Fatal("même seed : séquences différentes")
		}
		v, vbFloat := a.float64(), b.float64()
		if v != vbFloat || v < 0 || v >= 1 {
			t.Fatalf("float64 divergente ou hors de [0,1) : %v vs %v", v, vbFloat)
		}
		n, nb := a.intn(7), b.intn(7)
		if n != nb || n < 0 || n >= 7 {
			t.Fatalf("intn(7) divergente ou hors de [0,7) : %d vs %d", n, nb)
		}
		if a.nextUint64() != b.nextUint64() {
			t.Fatal("même seed : séquences différentes après consommation")
		}
	}
}

func TestXorshiftPerm(t *testing.T) {
	p := newXorshift(123).perm(btnCount)
	if len(p) != btnCount {
		t.Fatalf("taille %d, attendu %d", len(p), btnCount)
	}
	if !reflect.DeepEqual(p, newXorshift(123).perm(btnCount)) {
		t.Fatal("permission non déterministe")
	}
	seen := make(map[int]bool)
	for _, v := range p {
		if v < 0 || v >= btnCount || seen[v] {
			t.Fatalf("permission invalide : %v", p)
		}
		seen[v] = true
	}
}
