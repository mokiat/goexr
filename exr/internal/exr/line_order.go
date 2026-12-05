package exr

import (
	"fmt"

	"github.com/mokiat/gblob"
)

type LineOrder uint8

const (
	LineOrderIncreasingY LineOrder = 0
	LineOrderDecreasingY LineOrder = 1
	LineOrderRandomY     LineOrder = 2
)

func ReadLineOrder(in gblob.TypedReader, target *LineOrder) error {
	order, err := in.ReadUint8()
	if err != nil {
		return err
	}
	*target = LineOrder(order)
	return nil
}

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
