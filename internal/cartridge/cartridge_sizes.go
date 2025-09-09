package cartridge

import "math"

type CartridgeSize byte

// Returns the ROM size in KiB
func (b CartridgeSize) Size() uint {
	return 32 * (1 << b)
}

func (b CartridgeSize) Banks() uint {
	r := math.Pow(2, float64(b+1))
	return uint(r)
}

type MemorySize byte

// Returns the SRAM size in KiB
func (b MemorySize) Size() uint {
	switch b {
	case 0x02:
		return 8
	case 0x03:
		return 32
	case 0x04:
		return 128
	case 0x05:
		return 64
	}

	return 0
}
