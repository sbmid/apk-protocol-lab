package seawar

import "encoding/binary"

type Writer struct {
	buf []byte
}

func NewWriter() *Writer {
	return &Writer{buf: make([]byte, 0, 128)}
}

func (w *Writer) Raw(b []byte) *Writer {
	w.buf = append(w.buf, b...)
	return w
}

func (w *Writer) I8(v int8) *Writer {
	w.buf = append(w.buf, byte(v))
	return w
}

func (w *Writer) I16(v int16) *Writer {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], uint16(v))
	return w.Raw(b[:])
}

func (w *Writer) I32(v int32) *Writer {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(v))
	return w.Raw(b[:])
}

func (w *Writer) U32(v uint32) *Writer {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return w.Raw(b[:])
}

func (w *Writer) I64(v int64) *Writer {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(v))
	return w.Raw(b[:])
}

func (w *Writer) Str(s string) *Writer {
	b := []byte(s)
	return w.I16(int16(len(b))).Raw(b)
}

func (w *Writer) Bytes() []byte {
	return w.buf
}

type Reader struct {
	b []byte
	p int
}

func NewReader(buf []byte) *Reader {
	return &Reader{b: buf}
}

func (r *Reader) I8() int8 {
	v := int8(r.b[r.p])
	r.p++
	return v
}

func (r *Reader) Bool() bool {
	return r.b[r.p] == 1 && func() bool { r.p++; return true }() || func() bool { r.p++; return false }()
}

func (r *Reader) I16() int16 {
	v := int16(binary.BigEndian.Uint16(r.b[r.p:]))
	r.p += 2
	return v
}

func (r *Reader) U16() uint16 {
	v := binary.BigEndian.Uint16(r.b[r.p:])
	r.p += 2
	return v
}

func (r *Reader) I32() int32 {
	v := int32(binary.BigEndian.Uint32(r.b[r.p:]))
	r.p += 4
	return v
}

func (r *Reader) I64() int64 {
	v := int64(binary.BigEndian.Uint64(r.b[r.p:]))
	r.p += 8
	return v
}

func (r *Reader) Str() string {
	n := int(r.I16())
	if n <= 0 {
		return ""
	}
	v := string(r.b[r.p : r.p+n])
	r.p += n
	return v
}

func (r *Reader) Sized() []byte {
	n := int(r.U16())
	inner := r.b[r.p : r.p+n]
	r.p += n
	return inner
}

func (r *Reader) SkipSized() {
	_ = r.Sized()
}

func ListOf[T any](r *Reader, fn func(*Reader) T) []T {
	inner := NewReader(r.Sized())
	if len(inner.b) < 2 {
		return []T{}
	}
	count := int(inner.U16())
	out := make([]T, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, fn(inner))
	}
	return out
}

func lz4Decompress(src []byte, origSize int) []byte {
	out := make([]byte, origSize)
	sp := 0
	dp := 0
	for sp < len(src) {
		token := src[sp]
		sp++
		litLen := int(token >> 4)
		if litLen == 15 {
			for {
				b := src[sp]
				sp++
				litLen += int(b)
				if b != 255 {
					break
				}
			}
		}
		copy(out[dp:], src[sp:sp+litLen])
		sp += litLen
		dp += litLen
		if sp >= len(src) {
			break
		}
		offset := int(binary.LittleEndian.Uint16(src[sp:]))
		sp += 2
		matchLen := int(token & 0x0f)
		if matchLen == 15 {
			for {
				b := src[sp]
				sp++
				matchLen += int(b)
				if b != 255 {
					break
				}
			}
		}
		matchLen += 4
		for i := 0; i < matchLen; i++ {
			out[dp] = out[dp-offset]
			dp++
		}
	}
	return out[:dp]
}
