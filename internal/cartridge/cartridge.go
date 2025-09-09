package cartridge

import "os"

type Cartridge struct {
	Header *Header
}

func LoadFrom(path string) (*Cartridge, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return Load(data)
}

func Load(data []byte) (cart *Cartridge, err error) {
	cart = &Cartridge{}
	if cart.Header, err = ParseHeader(data[:]); err != nil {
		return nil, err
	}

	return cart, nil
}
