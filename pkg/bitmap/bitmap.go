package bitmap

type Bitmap struct {
	bits []byte
	size int
}

func NewBitmap(size int) *Bitmap {
	if size == 0 {
		size = 250
	}
	return &Bitmap{bits: make([]byte, size), size: size * 8}
}

func (bm *Bitmap) Set(id string) {
	// 计算id在哪个bit
	idx := hash(id) % bm.size
	// 计算id在哪个byte
	byteIdx := idx / 8
	// 计算在某个字节中的哪个bit位
	bitIdx := idx % 8
	// 将对应位置赋值为1，这里的位是从低位开始的，也就是数轴的右边开始往左数
	bm.bits[byteIdx] |= 1 << bitIdx

}

func (bm *Bitmap) IsSet(id string) bool {
	// 计算id在哪个bit
	idx := hash(id) % bm.size
	// 计算id在哪个byte
	byteIdx := idx / 8
	// 计算在某个字节中的哪个bit位
	bitIdx := idx % 8
	// 检测对应位置是否为1，也就是是否设置了值
	return (bm.bits[byteIdx] & (1 << bitIdx)) != 0
}

func (bm *Bitmap) Export() []byte {
	return bm.bits
}

func Load(bits []byte) *Bitmap {
	if len(bits) == 0 {
		return NewBitmap(0)
	}
	return &Bitmap{bits: bits, size: len(bits) * 8}
}

func hash(id string) int {
	seed := 131313
	hash := 0
	for _, c := range id {
		hash = hash*seed + int(c)
	}
	return hash & 0x7FFFFFFF
}
