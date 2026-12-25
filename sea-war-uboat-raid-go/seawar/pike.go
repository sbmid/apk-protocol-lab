package seawar

import "encoding/binary"

func linearity(k uint32) uint32 {
	t := k ^ (k >> 6) ^ (k >> 31) ^ (k >> 4) ^ (k >> 2) ^ (k >> 1)
	return (t << 31) | (k >> 1)
}

type Pike struct {
	ok    bool
	dis   [3][2]int
	bufs  [3][64]uint32
	idx   [3]int
	carry [3]uint32
	ks    []byte
	pos   int
}

func NewPike(key []byte) *Pike {
	p := &Pike{}
	if len(key) < 8 {
		return p
	}
	k1 := binary.BigEndian.Uint32(key[0:4])
	k2 := binary.BigEndian.Uint32(key[4:8])
	if (k1 | k2) == 0 {
		return p
	}
	p.ok = true
	seed := ((k1 & 0x1fe0) << 11) | ((k1 >> 15) & 0xff) | ((k2 &^ 7) << 21) | (0xff00 & (k2 >> 15))
	msd := seed ^ 0x05027919
	seeds := [3]uint32{
		msd,
		((msd << 1) & 0xaaaaaaaa) | ((msd >> 1) & 0x55555555),
		^(((msd << 4) & 0xf0f0f0f0) | ((msd >> 4) & 0x0f0f0f0f)),
	}
	p.dis = [3][2]int{{55, 24}, {57, 7}, {58, 19}}
	p.idx = [3]int{63, 63, 63}
	for i, s := range seeds {
		x := linearity(s)
		for j := 0; j < 64; j++ {
			for n := 0; n < 32; n++ {
				x = linearity(x)
			}
			p.bufs[i][j] = x
		}
	}
	return p
}

func (p *Pike) clock(i int) {
	p.idx[i] = (p.idx[i] + 1) & 63
	d1, d2 := p.dis[i][0], p.dis[i][1]
	a := p.bufs[i][(p.idx[i]-d1)&63]
	b := p.bufs[i][(p.idx[i]-d2)&63]
	v := a + b
	p.bufs[i][p.idx[i]] = v
	if v < a || v < b {
		p.carry[i] = 1
	} else {
		p.carry[i] = 0
	}
}

func (p *Pike) generate() {
	out := make([]byte, 4096)
	for n := 0; n < 1024; n++ {
		s := p.carry[0] + p.carry[1] + p.carry[2]
		if s == 0 || s == 3 {
			p.clock(0)
			p.clock(1)
			p.clock(2)
		} else {
			want := uint32(0)
			if s == 2 {
				want = 1
			}
			for i := 0; i < 3; i++ {
				if p.carry[i] == want {
					p.clock(i)
				}
			}
		}
		word := p.bufs[0][p.idx[0]] ^ p.bufs[1][p.idx[1]] ^ p.bufs[2][p.idx[2]]
		binary.LittleEndian.PutUint32(out[n*4:], word)
	}
	p.ks = out
	p.pos = 0
}

func (p *Pike) Codec(data []byte) []byte {
	if !p.ok {
		return data
	}
	out := make([]byte, len(data))
	copy(out, data)
	for i := range out {
		if p.pos >= len(p.ks) {
			p.generate()
		}
		out[i] ^= p.ks[p.pos]
		p.pos++
	}
	return out
}
