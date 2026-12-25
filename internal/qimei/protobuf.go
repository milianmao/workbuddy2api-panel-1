package qimei

import "encoding/binary"

// 手写 protobuf 编码器：只发出去两个嵌套 message，不需要 protoc / 反射，
// 也不引 google.golang.org/protobuf（它已是 indirect，再升成 direct 会动 go.mod）。

func pbVarint(v uint64) []byte {
	var buf [10]byte
	n := binary.PutUvarint(buf[:], v)
	return append([]byte(nil), buf[:n]...)
}

func pbTag(field int, wire byte) []byte {
	return pbVarint(uint64(field)<<3 | uint64(wire))
}

// pbStr 写一个 length-delimited 字段（wire type 2）。
func pbStr(field int, value string) []byte {
	out := pbTag(field, 2)
	out = append(out, pbVarint(uint64(len(value)))...)
	return append(out, value...)
}

// pbInt 写一个 varint 字段（wire type 0）。
func pbInt(field int, v uint64) []byte {
	return append(pbTag(field, 0), pbVarint(v)...)
}

// pbField 扫顶层字段，返回 字段号 → 首次出现的原始值。
// wire type 1 / 5 直接跳过；遇到非法 wire type（如响应尾部的 0x0e 填充）就停，
// 不当错误 —— 服务端会在尾部补填充字节，扫到底只会拿到垃圾。
func pbField(b []byte) map[int][]byte {
	out := map[int][]byte{}
	i := 0
	for i < len(b) {
		key, n := binary.Uvarint(b[i:])
		if n <= 0 {
			break
		}
		i += n
		field, wire := int(key>>3), byte(key&7)
		switch wire {
		case 2:
			l, n := binary.Uvarint(b[i:])
			if n <= 0 || uint64(len(b)-i-n) < l {
				return out
			}
			i += n
			if _, dup := out[field]; !dup {
				out[field] = b[i : i+int(l)]
			}
			i += int(l)
		case 0:
			_, n := binary.Uvarint(b[i:])
			if n <= 0 {
				return out
			}
			i += n
		case 1:
			i += 8
		case 5:
			i += 4
		default:
			return out
		}
	}
	return out
}

// pad16 把 protobuf 补到 16 的倍数，填充字节本身必须是**合法的 protobuf 字段序列**。
//
// 服务端解密后按 protobuf 解析，裸字节会让它在填充处解析失败（表现为 -11）。
// 用 field 14 varint 0（0x70 0x00，2 字节）与 field 500 varint 0（0xa0 0x1f 0x00，
// 3 字节）凑任意长度；两者都是未使用字段，解析器当未知字段跳过。
//
// need == 0 也要补满 16 字节：服务端无条件剥掉末尾那一块，长度正好对齐时若原样发出去，
// 最后 16 字节真实数据会被当成填充丢掉（同样 -11）。
func pad16(b []byte) []byte {
	need := (16 - len(b)%16) % 16
	if need == 0 {
		need = 16
	}
	switch {
	case need == 9:
		// 官方样本就是这个形状：9 个 0x09。
		return append(b, 0x09, 0x09, 0x09, 0x09, 0x09, 0x09, 0x09, 0x09, 0x09)
	case need%2 == 0:
		for i := 0; i < need/2; i++ {
			b = append(b, 0x70, 0x00)
		}
		return b
	case need >= 3:
		b = append(b, 0xa0, 0x1f, 0x00)
		for i := 0; i < (need-3)/2; i++ {
			b = append(b, 0x70, 0x00)
		}
		return b
	default: // need == 1 → 补 17
		b = append(b, 0xa0, 0x1f, 0x00)
		for i := 0; i < 7; i++ {
			b = append(b, 0x70, 0x00)
		}
		return b
	}
}
