package actionbuttons

import "time"

// xorshift est un générateur léger (xorshift64*) sans verrou global ni allocation,
// préférable à math/rand pour les effets visuels répétés dans la boucle WASM.
type xorshift uint64

func newXorshift(seed int64) *xorshift {
	s := uint64(seed)
	if s == 0 {
		s = uint64(time.Now().UnixNano())
	}
	if s == 0 {
		s = 0x9e3779b97f4a7c15
	}
	x := xorshift(s)
	return &x
}

func (x *xorshift) nextUint64() uint64 {
	v := uint64(*x)
	v ^= v >> 12
	v ^= v << 25
	v ^= v >> 27
	*x = xorshift(v)
	return v * 0x2545F4914F6CDD1D
}

func (x *xorshift) float64() float64 {
	return float64(x.nextUint64()>>11) / (1 << 53)
}

func (x *xorshift) intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(x.nextUint64() % uint64(n))
}

func (x *xorshift) perm(n int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := x.intn(i + 1)
		p[i], p[j] = p[j], p[i]
	}
	return p
}
