package qimei

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"math/big"
)

// 本文件的四个原语都是协议写死的，**不能**换成更"正确"的现代算法：
// snowflake 侧按这套算法验签与解密，换算法只会拿到 -11 / -17。

// aesCBCEncrypt 标准 AES-128-CBC，不加填充：调用方保证 plain 是 16 的倍数
// （buildBody 里内外两层都先补齐再送进来）。
func aesCBCEncrypt(key, iv, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(plain)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("aes-cbc: 明文长度 %d 不是 %d 的倍数", len(plain), aes.BlockSize)
	}
	out := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, plain)
	return out, nil
}

// aesCBCDecrypt 只用于回解响应：逐块解密，不去填充（服务端返回的尾部是 protobuf
// 填充字节，去填充会把 field 3 的 ticket 截掉）。
func aesCBCDecrypt(key, iv, ct []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(ct)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("aes-cbc: 密文长度 %d 不是 %d 的倍数", len(ct), aes.BlockSize)
	}
	out := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, ct)
	return out, nil
}

// chacha20Block 是**原始 DJB ChaCha20**（64 位 counter + 64 位 nonce），
// 不是 RFC 8439 的 32 位 counter + 96 位 nonce。两者在 counter=0、
// nonce 高 4 字节为 0 时状态完全一致，但 counter 溢出行为不同，签名路径只用一个
// 块（counter 恒 0），故这里按原始定义写死，不引 x/crypto。
func chacha20Block(key []byte, counter uint64, nonce []byte) [64]byte {
	var s [16]uint32
	s[0], s[1], s[2], s[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	for i := 0; i < 8; i++ {
		s[4+i] = binary.LittleEndian.Uint32(key[4*i:])
	}
	s[12] = uint32(counter)
	s[13] = uint32(counter >> 32)
	s[14] = binary.LittleEndian.Uint32(nonce[0:4])
	s[15] = binary.LittleEndian.Uint32(nonce[4:8])

	w := s
	for i := 0; i < 10; i++ {
		quarterRound(&w, 0, 4, 8, 12)
		quarterRound(&w, 1, 5, 9, 13)
		quarterRound(&w, 2, 6, 10, 14)
		quarterRound(&w, 3, 7, 11, 15)
		quarterRound(&w, 0, 5, 10, 15)
		quarterRound(&w, 1, 6, 11, 12)
		quarterRound(&w, 2, 7, 8, 13)
		quarterRound(&w, 3, 4, 9, 14)
	}

	var out [64]byte
	for i := 0; i < 16; i++ {
		binary.LittleEndian.PutUint32(out[4*i:], w[i]+s[i])
	}
	return out
}

func quarterRound(s *[16]uint32, a, b, c, d int) {
	s[a] += s[b]
	s[d] ^= s[a]
	s[d] = s[d]<<16 | s[d]>>16
	s[c] += s[d]
	s[b] ^= s[c]
	s[b] = s[b]<<12 | s[b]>>20
	s[a] += s[b]
	s[d] ^= s[a]
	s[d] = s[d]<<8 | s[d]>>24
	s[c] += s[d]
	s[b] ^= s[c]
	s[b] = s[b]<<7 | s[b]>>25
}

// chacha20XOR 的 nonce16 是 OpenSSL 风格 IV：前 8 字节 counter（LE64）+ 后 8 字节 nonce。
func chacha20XOR(data, key, nonce16 []byte) []byte {
	counter := binary.LittleEndian.Uint64(nonce16[0:8])
	nonce := nonce16[8:16]
	out := make([]byte, len(data))
	for pos := 0; pos < len(data); pos += 64 {
		ks := chacha20Block(key, counter, nonce)
		end := min(pos+64, len(data))
		for i := pos; i < end; i++ {
			out[i] = data[i] ^ ks[i-pos]
		}
		counter++
	}
	return out
}

// 签名常量（sn 段 34 字节的布局：头 4 + 2 + 时间 4 + 混淆 16 + 尾 8）。
var (
	snHead      = []byte{0x4c, 0x43, 0x85, 0x10}
	chachaNonce = []byte{0, 0, 0, 0, 0, 0, 0, 0, 0xa3, 0xa2, 0x44, 0xef, 0x7f, 0xe5, 0xa4, 0x65}
	v0Prefix    = []byte{0xb4, 0x35, 0xb4, 0x06, 0x9b, 0x69, 0xad, 0x11, 0xed, 0x30, 0x96, 0x51, 0xf7, 0xdb, 0xfa, 0x2d}
	signTail    = []byte{0x78, 0x56, 0x34, 0x12}
)

// sign 生成报文的 sn 段。MD5 是协议指定的（弱哈希在这里不是可选项）。
func sign(material []byte, fracUs uint32) []byte {
	first := md5.Sum(material)

	var key [32]byte
	binary.LittleEndian.PutUint32(key[0:4], fracUs)
	transformed := chacha20XOR(first[:], key[:], chachaNonce)

	dk := [8]byte{0x28, transformed[5], 0x47, 0x2b, first[4], 0x2c, 0x4c, 0x4b}
	second := md5.Sum(append(append([]byte{}, v0Prefix...), dk[:]...))

	var mask [16]byte
	copy(mask[0:4], first[0:4])
	mask[4] = byte(fracUs >> 24)
	copy(mask[8:12], transformed[1:5])
	copy(mask[12:16], signTail)

	out := make([]byte, 0, 34)
	out = append(out, snHead...)
	out = append(out, first[4], transformed[5])
	out = append(out, byte(fracUs>>24), byte(fracUs>>16), byte(fracUs>>8), byte(fracUs))
	for i := 0; i < 16; i++ {
		out = append(out, mask[i]^second[i]^dk[i&7])
	}
	return append(out, make([]byte, 8)...)
}

// rsaKey 是 snowflake 的 2048 位公钥；只加密 key||iv 这一段对称材料。
type rsaKey struct {
	n *big.Int
	e *big.Int
	k int // 模数字节数
}

// encryptRaw 裸 PKCS#1 v1.5：填充字节由调用方给（必须全非零、长度 k-len(data)-3）。
// 不用 crypto/rsa.EncryptPKCS1v15 是因为它自己生成随机填充，本文件的 KAT 就没法
// 逐字节固定下来；协议本身只要填充合法，服务器解出 key||iv 即可。
func (r rsaKey) encryptRaw(data, pad []byte) ([]byte, error) {
	if len(pad) < 8 {
		return nil, fmt.Errorf("rsa: PKCS#1 v1.5 至少需要 8 字节填充，给了 %d", len(pad))
	}
	if len(pad)+len(data)+3 != r.k {
		return nil, fmt.Errorf("rsa: 填充后长度不匹配：%d + %d + 3 != %d", len(pad), len(data), r.k)
	}
	em := make([]byte, 0, r.k)
	em = append(em, 0x00, 0x02)
	em = append(em, pad...)
	em = append(em, 0x00)
	em = append(em, data...)

	c := new(big.Int).Exp(new(big.Int).SetBytes(em), r.e, r.n)
	out := make([]byte, r.k)
	c.FillBytes(out)
	return out, nil
}
