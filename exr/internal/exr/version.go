package exr

import (
	"github.com/mokiat/gblob"
)

// SupportedVersionNumber is the only OpenEXR file format version number that
// this package can decode.
const SupportedVersionNumber = 2

// Version is the four-byte version field that follows the magic sequence in
// an OpenEXR file.
//
// Its 8 least significant bits hold the file format version number (see
// Number) and its 24 most significant bits hold flags that describe the
// file layout (see HasFlag).
type Version int32

// ReadFrom reads a little-endian int32 from in into v.
//
// It returns an error if in holds fewer than four bytes. In that case v is
// left unchanged.
func (v *Version) ReadFrom(in gblob.TypedReader) error {
	value, err := in.ReadInt32()
	if err != nil {
		return err
	}
	*v = Version(value)
	return nil
}

// Number returns the file format version number, held in the 8 least
// significant bits of v.
func (v Version) Number() int {
	return int(v & 0xFF)
}

// IsSupported reports whether the version number of v is
// SupportedVersionNumber. Flags are not taken into account.
func (v Version) IsSupported() bool {
	return v.Number() == SupportedVersionNumber
}

// HasFlag reports whether all bits of flag are set in v.
func (v Version) HasFlag(flag Flag) bool {
	return int32(v)&int32(flag) == int32(flag)
}

// Flag is a single bit of the version field that describes the file layout.
// Bits are counted from 0, the least significant bit.
type Flag int32

const (
	// FlagTiled (bit 9) marks a single-part file that stores its pixels in
	// tiles instead of scan lines.
	FlagTiled Flag = 1 << 9

	// FlagLongName (bit 10) marks a file whose attribute names, attribute
	// type names and channel names can be up to 255 bytes long, instead of
	// up to 31.
	FlagLongName Flag = 1 << 10

	// FlagNonImage (bit 11) marks a file that holds at least one part with
	// deep data.
	FlagNonImage Flag = 1 << 11

	// FlagMultipart (bit 12) marks a file that holds more than one part.
	FlagMultipart Flag = 1 << 12
)
