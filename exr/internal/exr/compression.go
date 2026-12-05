package exr

import (
	"fmt"

	"github.com/mokiat/gblob"
)

// Compression is the method used to compress the pixel data of an EXR image.
// It is the value of the compression header attribute, stored as a single
// unsigned byte.
type Compression uint8

const (
	// CompressionNone means that the pixel data is not compressed.
	CompressionNone Compression = 0

	// CompressionRLE means that each scan line is compressed with run-length
	// encoding.
	CompressionRLE Compression = 1

	// CompressionZIPS means that each scan line is compressed with zlib.
	CompressionZIPS Compression = 2

	// CompressionZIP means that each block of 16 scan lines is compressed
	// with zlib.
	CompressionZIP Compression = 3

	// CompressionPIZ means that each block of 32 scan lines is compressed
	// with a wavelet transform followed by Huffman encoding.
	CompressionPIZ Compression = 4

	// CompressionPXR24 means that each block of 16 scan lines is compressed
	// with zlib, after 32-bit floats are rounded to 24 bits. It is lossy.
	CompressionPXR24 Compression = 5

	// CompressionB44 means that each block of 32 scan lines is compressed
	// in fixed-size 4x4 pixel blocks. It is lossy.
	CompressionB44 Compression = 6

	// CompressionB44A is like CompressionB44, but stores 4x4 pixel blocks
	// in which all pixels have the same value in less space. It is lossy.
	CompressionB44A Compression = 7
)

// ReadFrom reads a single byte from in into c.
//
// The value is not validated, so it can be outside the known compression
// methods. If in is empty, io.EOF is returned and c is left unchanged.
func (c *Compression) ReadFrom(in gblob.TypedReader) error {
	v, err := in.ReadUint8()
	if err != nil {
		return err
	}
	*c = Compression(v)
	return nil
}

// LineCount returns the number of scan lines that c compresses together in
// one block.
//
// It panics if c is not one of the known compression methods.
func (c Compression) LineCount() int {
	switch c {
	case CompressionNone:
		return 1
	case CompressionRLE:
		return 1
	case CompressionZIPS:
		return 1
	case CompressionZIP:
		return 16
	case CompressionPIZ:
		return 32
	case CompressionPXR24:
		return 16
	case CompressionB44:
		return 32
	case CompressionB44A:
		return 32
	default:
		panic(fmt.Errorf("unknown compression type %d", c))
	}
}

// String returns the name of c, such as "ZIP", or "UNKNOWN(n)" for a value
// n that is not a known compression method.
func (c Compression) String() string {
	switch c {
	case CompressionNone:
		return "NONE"
	case CompressionRLE:
		return "RLE"
	case CompressionZIPS:
		return "ZIPS"
	case CompressionZIP:
		return "ZIP"
	case CompressionPIZ:
		return "PIZ"
	case CompressionPXR24:
		return "PXR24"
	case CompressionB44:
		return "B44"
	case CompressionB44A:
		return "B44A"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", c)
	}
}
