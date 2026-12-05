package exr

import (
	"encoding/binary"
	"io"

	"github.com/mokiat/gblob"
)

var order = binary.LittleEndian

func Read(in io.Reader, data any) error {
	return binary.Read(in, order, data)
}

func ReadNullTerminatedString[T ~string](in gblob.TypedReader, target *T) error {
	var buffer []byte
	for {
		var char byte
		char, err := in.ReadUint8()
		if err != nil {
			return err
		}
		if char == 0x00 {
			break
		}
		buffer = append(buffer, char)
	}
	*target = T(buffer)
	return nil
}
