package exr

import (
	"fmt"

	"github.com/mokiat/gblob"
)

// LineOrder is the order in which the scan line blocks of an EXR image are
// stored in the file. It is the value of the lineOrder header attribute,
// stored as a single unsigned byte.
type LineOrder uint8

const (
	// LineOrderIncreasingY means that blocks are stored from the top of the
	// image to the bottom, in increasing y order.
	LineOrderIncreasingY LineOrder = 0

	// LineOrderDecreasingY means that blocks are stored from the bottom of
	// the image to the top, in decreasing y order.
	LineOrderDecreasingY LineOrder = 1

	// LineOrderRandomY means that blocks can be stored in any order. It is
	// only used by tiled images.
	LineOrderRandomY LineOrder = 2
)

// ReadFrom reads a single byte from in into o.
//
// The value is not validated, so it can be outside the known line orders.
// If in is empty, io.EOF is returned and o is left unchanged.
func (o *LineOrder) ReadFrom(in gblob.TypedReader) error {
	order, err := in.ReadUint8()
	if err != nil {
		return err
	}
	*o = LineOrder(order)
	return nil
}

// String returns the name of o as it appears in the EXR specification, such
// as "INCREASING_Y", or "UNKNOWN(n)" for a value n that is not a known line
// order.
func (o LineOrder) String() string {
	switch o {
	case LineOrderIncreasingY:
		return "INCREASING_Y"
	case LineOrderDecreasingY:
		return "DECREASING_Y"
	case LineOrderRandomY:
		return "RANDOM_Y"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", o)
	}
}
