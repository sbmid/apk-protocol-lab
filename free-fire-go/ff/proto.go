package ff

import (
	"bytes"
	"fmt"
	"sort"
)

// ProtoField represents a single protobuf field entry to encode.
type ProtoField struct {
	Field int
	Value any // uint64, int, int64, bool, string, or []byte
}

func appendVarint(dst []byte, v uint64) []byte {
	for v > 0x7f {
		dst = append(dst, byte((v&0x7f)|0x80))
		v >>= 7
	}
	return append(dst, byte(v))
}

func EncodeProto(fields []ProtoField) []byte {
	var out []byte
	for _, f := range fields {
		switch v := f.Value.(type) {
		case uint64:
			out = appendVarint(out, uint64(f.Field<<3)|0)
			out = appendVarint(out, v)
		case int64:
			out = appendVarint(out, uint64(f.Field<<3)|0)
			out = appendVarint(out, uint64(v))
		case int:
			out = appendVarint(out, uint64(f.Field<<3)|0)
			out = appendVarint(out, uint64(v))
		case bool:
			out = appendVarint(out, uint64(f.Field<<3)|0)
			if v {
				out = appendVarint(out, 1)
			} else {
				out = appendVarint(out, 0)
			}
		case string:
			b := []byte(v)
			out = appendVarint(out, uint64(f.Field<<3)|2)
			out = appendVarint(out, uint64(len(b)))
			out = append(out, b...)
		case []byte:
			out = appendVarint(out, uint64(f.Field<<3)|2)
			out = appendVarint(out, uint64(len(v)))
			out = append(out, v...)
		}
	}
	return out
}

func EncodeProtoMap(m map[int][]any) []byte {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	var entries []ProtoField
	for _, k := range keys {
		for _, v := range m[k] {
			entries = append(entries, ProtoField{Field: k, Value: v})
		}
	}
	return EncodeProto(entries)
}

func readVarint(buf []byte, offset int) (uint64, int, error) {
	var val uint64
	var shift uint
	pos := offset
	for pos < len(buf) {
		b := buf[pos]
		pos++
		val |= uint64(b&0x7f) << shift
		if (b & 0x80) == 0 {
			return val, pos, nil
		}
		shift += 7
		if shift > 63 {
			return 0, pos, fmt.Errorf("invalid varint")
		}
	}
	return 0, pos, fmt.Errorf("unexpected end of varint")
}

// DecodeProtoAt decodes protobuf wire fields starting at offset. Returns nil on parse failure.
func DecodeProtoAt(buf []byte, offset int) map[int][]any {
	result := make(map[int][]any)
	pos := offset
	for pos < len(buf) {
		key, next, err := readVarint(buf, pos)
		if err != nil {
			return nil
		}
		pos = next
		field := int(key >> 3)
		wire := key & 7
		if field == 0 {
			return nil
		}
		switch wire {
		case 0:
			v, n, err := readVarint(buf, pos)
			if err != nil {
				return nil
			}
			pos = n
			result[field] = append(result[field], v)
		case 2:
			l, n, err := readVarint(buf, pos)
			if err != nil {
				return nil
			}
			pos = n
			if uint64(pos)+l > uint64(len(buf)) {
				return nil
			}
			result[field] = append(result[field], buf[pos:pos+int(l)])
			pos += int(l)
		case 5:
			if pos+4 > len(buf) {
				return nil
			}
			result[field] = append(result[field], buf[pos:pos+4])
			pos += 4
		case 1:
			if pos+8 > len(buf) {
				return nil
			}
			result[field] = append(result[field], buf[pos:pos+8])
			pos += 8
		default:
			return nil
		}
	}
	return result
}

func DecodeProto(buf []byte) map[int][]any {
	if direct := DecodeProtoAt(buf, 0); direct != nil {
		return direct
	}
	for off := 1; off <= 128 && off < len(buf); off++ {
		if cand := DecodeProtoAt(buf, off); len(cand) > 0 {
			return cand
		}
	}
	return map[int][]any{}
}

func decodeWithOffset(buf []byte, pred func(map[int][]any) bool, limit int) map[int][]any {
	maxOff := limit
	if maxOff > len(buf)-1 {
		maxOff = len(buf) - 1
	}
	for off := 0; off <= maxOff; off++ {
		if cand := DecodeProtoAt(buf, off); cand != nil && pred(cand) {
			return cand
		}
	}
	return nil
}

func firstUint(fields map[int][]any, field int) uint64 {
	vals := fields[field]
	if len(vals) == 0 {
		return 0
	}
	if u, ok := vals[0].(uint64); ok {
		return u
	}
	return 0
}

func hasUint(fields map[int][]any, field int) bool {
	vals := fields[field]
	if len(vals) == 0 {
		return false
	}
	_, ok := vals[0].(uint64)
	return ok
}

func firstBytes(fields map[int][]any, field int) []byte {
	vals := fields[field]
	if len(vals) == 0 {
		return nil
	}
	if b, ok := vals[0].([]byte); ok {
		return b
	}
	return nil
}

func firstStr(fields map[int][]any, field int) string {
	b := firstBytes(fields, field)
	if len(b) == 0 {
		return ""
	}
	return string(b)
}

func isJWT(b []byte) bool {
	return len(b) > 40 && bytes.HasPrefix(b, []byte("eyJ"))
}

func subMap(fields map[int][]any, field int) map[int][]any {
	b := firstBytes(fields, field)
	if len(b) == 0 {
		return map[int][]any{}
	}
	if m := DecodeProtoAt(b, 0); m != nil {
		return m
	}
	return map[int][]any{}
}

func subList(fields map[int][]any, field int) []map[int][]any {
	var out []map[int][]any
	for _, v := range fields[field] {
		if b, ok := v.([]byte); ok {
			if m := DecodeProtoAt(b, 0); m != nil {
				out = append(out, m)
			} else {
				out = append(out, map[int][]any{})
			}
		}
	}
	return out
}
