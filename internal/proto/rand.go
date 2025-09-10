package proto

var seed uint64 = 12374609238472845708

func Rnd() uint64 {
	seed ^= seed << 7
	seed ^= seed >> 9
	seed ^= seed << 8
	return seed
}
