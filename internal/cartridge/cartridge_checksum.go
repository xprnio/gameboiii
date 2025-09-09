package cartridge

func VerifyHeaderChecksum(h *Header, rom []byte) bool {
	var checksum uint8

	for adr := uint16(0x0134); adr <= 0x014C; adr++ {
		checksum = checksum - rom[adr] - 1
	}

	return checksum == h.HeaderChecksum
}
