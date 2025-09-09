package cartridge

import (
	"fmt"
	"io"
	"log"
)

type ColorFlag byte
type SuperFlag byte
type DestinationCode byte

const (
	CGB_None      ColorFlag = 0x00
	CGB_Only      ColorFlag = 0xC0
	CGB_Supported ColorFlag = 0x80
)

const (
	SGB_None      SuperFlag = 0x00
	SGB_Supported SuperFlag = 0x03
)

const (
	D_Japan    DestinationCode = 0x00
	D_Overseas DestinationCode = 0x01
)

type Header struct {
	Entrypoint   [4]byte
	NintendoLogo [48]byte

	// 0134 .. 0143
	Title [16]byte

	// Range: 013F .. 0142
	Manufacturer [4]byte
	// Range: 0143
	ColorMode ColorFlag

	// 0147
	CartridgeType CartridgeType
	CartridgeSize CartridgeSize
	MemorySize    MemorySize

	// 0144 .. 0145
	NewLicenseeCode [2]byte
	OldLicenseeCode byte

	DestinationCode DestinationCode

	Version byte

	HeaderChecksum byte
	GlobalChecksum byte

	// 0146
	SuperMode SuperFlag
}

func ParseHeader(data []byte) (head *Header, err error) {
	head = &Header{}

	counter := 0x0100

	counter, err = readInto(
		data, counter,
		len(head.Entrypoint),
		func(i int, b byte) bool {
			head.Entrypoint[i] = b
			return true
		},
	)

	switch {
	case err != nil:
		return nil, err
	default:
		log.Printf("Entrypoint loaded")
	}

	counter, err = readInto(
		data, counter,
		len(head.NintendoLogo),
		func(i int, b byte) bool {
			head.NintendoLogo[i] = b
			return true
		},
	)

	switch {
	case err != nil:
		return nil, err
	case !VerifyNintendoLogo(head.NintendoLogo):
		return nil, fmt.Errorf("Invalid Nintendo logo")
	default:
		log.Printf("Nintendo logo loaded")
	}

	counter, err = readInto(
		data, counter,
		len(head.Title),
		func(i int, b byte) bool {
			head.Title[i] = b
			return b != 0x00
		},
	)

	switch {
	case err != nil:
		return nil, err
	default:
		log.Printf("Title loaded: %s\n", head.Title)
	}

	// Try loading the manufacturer and CGB flag
	if counter <= 0x13F {
		counter = 0x13F

		counter, err = readInto(
			data, counter,
			len(head.Manufacturer),
			func(i int, b byte) bool {
				head.Manufacturer[i] = b
				return true
			},
		)

		switch {
		case err != nil:
			return nil, err
		case 0x00 == head.Manufacturer[0]|head.Manufacturer[1]:
			log.Println("Manufacturer: Unknown")
		default:
			log.Printf("Manufacturer: %s\n", head.Manufacturer)
		}

		counter, err = readInto(
			data, counter, 1,
			func(i int, b byte) bool {
				switch b {
				case byte(CGB_Supported):
					head.ColorMode = CGB_Supported
					log.Println("CGB: Supported")
				case byte(CGB_Only):
					head.ColorMode = CGB_Only
					log.Println("CGB: Required")
				default:
					head.ColorMode = CGB_None
					log.Println("CGB: None")
				}
				return true
			},
		)

		counter = 0x144
	}

	counter, err = readInto(
		data, counter,
		len(head.NewLicenseeCode),
		func(i int, b byte) bool {
			head.NewLicenseeCode[i] = b
			return true
		},
	)

	switch {
	case err != nil:
		return nil, err
	default:
		code := string(head.NewLicenseeCode[:])
		if name, ok := NewLicenseeCodes[code]; ok {
			log.Printf("Licensee (new): %s\n", name)
		}
	}

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			switch b {
			case byte(SGB_Supported):
				head.SuperMode = SGB_Supported
				log.Println("SGB: Supported")
			default:
				head.SuperMode = SGB_None
				log.Println("SGB: None")
			}

			return true
		},
	)

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			// TODO
			head.CartridgeType = CartridgeType(b)
			return true
		},
	)

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			head.CartridgeSize = CartridgeSize(b)
			return true
		},
	)

	log.Printf(
		"Cartridge Size: %d KiB (%d banks)\n",
		head.CartridgeSize.Size(),
		head.CartridgeSize.Banks(),
	)

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			head.MemorySize = MemorySize(b)
			return true
		},
	)

	log.Printf(
		"Cartridge SRAM Size: %d KiB\n",
		head.MemorySize.Size(),
	)

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			switch b {
			case byte(D_Japan):
				head.DestinationCode = D_Japan
				log.Printf("Destination: Japan + Overseas")
			case byte(D_Overseas):
				head.DestinationCode = D_Overseas
				log.Printf("Destination: Overseas")
			}

			return true
		},
	)

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			head.OldLicenseeCode = b
			return true
		},
	)

	switch {
	case err != nil:
		return nil, err
	case 0x33 == head.OldLicenseeCode:
	default:
		code := head.OldLicenseeCode
		if name, ok := OldLicenseeCodes[code]; ok {
			log.Printf("Licensee: %s\n", name)
		} else {
			log.Printf(
				"Licensee: Unknown (0x%X)\n",
				head.OldLicenseeCode,
			)
		}
	}

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			head.Version = b
			log.Printf("Version: 0x%.2X\n", head.Version)

			return true
		},
	)

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			head.HeaderChecksum = b
			return true
		},
	)

	counter, err = readInto(
		data, counter, 1,
		func(i int, b byte) bool {
			head.GlobalChecksum = b
			return true
		},
	)

	if VerifyHeaderChecksum(head, data) {
		log.Println("Header Checksum: Valid")
	} else {
		log.Println("Header Checksum: Invalid")
	}

	return head, nil
}

func readInto(
	data []byte,
	counter int,
	size int,
	insert func(i int, b byte) bool,
) (int, error) {
	for i := range size {
		if len(data) < counter {
			return counter, io.ErrUnexpectedEOF
		}

		log.Printf("  [0x%X]: 0x%X\n", counter, data[counter])
		if insert(i, data[counter]) {
			counter++
			continue
		}

		break
	}

	return counter, nil
}
