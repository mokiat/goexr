package exr

import (
	"fmt"

	"github.com/mokiat/gblob"
)

// Box2i is an axis-aligned rectangle of pixels, such as the data window or
// the display window of an EXR image. Both minimum and maximum coordinates
// are inclusive, so a box whose minimum and maximum are equal holds a single
// pixel.
type Box2i struct {

	// XMin is the x coordinate of the leftmost column of the box.
	XMin int32

	// YMin is the y coordinate of the topmost row of the box.
	YMin int32

	// XMax is the x coordinate of the rightmost column of the box.
	XMax int32

	// YMax is the y coordinate of the bottommost row of the box.
	YMax int32
}

// ReadFrom reads four little-endian int32 values from in into b, in the
// order XMin, YMin, XMax, YMax.
//
// The values are not validated, so the maximums can be smaller than the
// minimums. If in ends early, an error that names the field being read is
// returned, and the fields read before it are left overwritten.
func (b *Box2i) ReadFrom(in gblob.TypedReader) error {
	xmin, err := in.ReadInt32()
	if err != nil {
		return fmt.Errorf("reading min x: %w", err)
	}
	b.XMin = xmin

	ymin, err := in.ReadInt32()
	if err != nil {
		return fmt.Errorf("reading min y: %w", err)
	}
	b.YMin = ymin

	xmax, err := in.ReadInt32()
	if err != nil {
		return fmt.Errorf("reading max x: %w", err)
	}
	b.XMax = xmax

	ymax, err := in.ReadInt32()
	if err != nil {
		return fmt.Errorf("reading max y: %w", err)
	}
	b.YMax = ymax

	return nil
}

// Width returns the number of columns in b, or 0 if XMax is smaller than
// XMin.
func (b Box2i) Width() int {
	return max(0, int(b.XMax)-int(b.XMin)+1)
}

// Height returns the number of rows in b, or 0 if YMax is smaller than
// YMin.
func (b Box2i) Height() int {
	return max(0, int(b.YMax)-int(b.YMin)+1)
}

// Contains reports whether every edge of other lies within b, edges
// included. A box contains itself.
func (b Box2i) Contains(other Box2i) bool {
	return other.XMin >= b.XMin &&
		other.XMax <= b.XMax &&
		other.YMin >= b.YMin &&
		other.YMax <= b.YMax
}
