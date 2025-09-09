package cartridge

type CartridgeType byte

const (
	Type_ROM_ONLY                       CartridgeType = 0x00
	Type_MBC1                           CartridgeType = 0x01
	Type_MBC1_RAM                       CartridgeType = 0x02
	Type_MBC1_RAM_BATTERY               CartridgeType = 0x03
	Type_MBC2                           CartridgeType = 0x05
	Type_MBC2_BATTERY                   CartridgeType = 0x06
	Type_ROM_RAM                        CartridgeType = 0x08
	Type_ROM_RAM_BATTERY                CartridgeType = 0x09
	Type_MMM01                          CartridgeType = 0x0B
	Type_MMM01_RAM                      CartridgeType = 0x0C
	Type_MMM01_RAM_BATTERY              CartridgeType = 0x0D
	Type_MBC3_TIMER_BATTERY             CartridgeType = 0x0F
	Type_MBC3_TIMER_RAM_BATTERY         CartridgeType = 0x10
	Type_MBC3                           CartridgeType = 0x11
	Type_MBC3_RAM                       CartridgeType = 0x12
	Type_MBC3_RAM_BATTERY               CartridgeType = 0x13
	Type_MBC5                           CartridgeType = 0x19
	Type_MBC5_RAM                       CartridgeType = 0x1A
	Type_MBC5_RAM_BATTERY               CartridgeType = 0x1B
	Type_MBC5_RUMBLE                    CartridgeType = 0x1C
	Type_MBC5_RUMBLE_RAM                CartridgeType = 0x1D
	Type_MBC5_RUMBLE_RAM_BATTERY        CartridgeType = 0x1E
	Type_MBC6                           CartridgeType = 0x20
	Type_MBC7_SENSOR_RUMBLE_RAM_BATTERY CartridgeType = 0x22
	Type_POCKET_CAMERA                  CartridgeType = 0xFC
	Type_BANDAI_TAMA5                   CartridgeType = 0xFD
	Type_HuC3                           CartridgeType = 0xFE
	Type_HuC1_RAM_BATTERY               CartridgeType = 0xFF
)
