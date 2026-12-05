package exr

import "github.com/mokiat/gblob"

// AttributeName is the name of an EXR header attribute.
//
// In a file, each attribute starts with its name, stored as a null-terminated
// string. An empty name, which is a single null byte, marks the end of the
// header.
type AttributeName string

// Names of the attributes that every EXR header must contain.
const (
	// AttributeNameChannels names the attribute that describes the image
	// channels. Its type is AttributeTypeChannelList.
	AttributeNameChannels AttributeName = "channels"

	// AttributeNameCompression names the attribute that holds the compression
	// method of the pixel data. Its type is AttributeTypeCompression.
	AttributeNameCompression AttributeName = "compression"

	// AttributeNameDataWindow names the attribute that holds the bounds of the
	// pixels stored in the file. Its type is AttributeTypeBox2i.
	AttributeNameDataWindow AttributeName = "dataWindow"

	// AttributeNameDisplayWindow names the attribute that holds the bounds of
	// the image as it should be displayed. Its type is AttributeTypeBox2i.
	AttributeNameDisplayWindow AttributeName = "displayWindow"

	// AttributeNameLineOrder names the attribute that holds the order in
	// which the scan line blocks are stored. Its type is AttributeTypeLineOrder.
	AttributeNameLineOrder AttributeName = "lineOrder"

	// AttributeNamePixelAspectRatio names the attribute that holds the ratio
	// of a pixel's width to its height. Its type is AttributeTypeFloat.
	AttributeNamePixelAspectRatio AttributeName = "pixelAspectRatio"

	// AttributeNameScreenWindowCenter names the attribute that holds the
	// center of the screen window. Its type is AttributeTypeV2f.
	AttributeNameScreenWindowCenter AttributeName = "screenWindowCenter"

	// AttributeNameScreenWindowWidth names the attribute that holds the width
	// of the screen window. Its type is AttributeTypeFloat.
	AttributeNameScreenWindowWidth AttributeName = "screenWindowWidth"
)

// ReadAttributeName reads a null-terminated attribute name from in into
// target. The terminating null byte is consumed but is not part of the name.
// An empty name means that the end of the header was reached.
//
// The name length is not limited, so a missing terminator causes the rest of
// in to be read. If in ends before the terminator, an error is returned.
func ReadAttributeName(in gblob.TypedReader, target *AttributeName) error {
	return ReadNullTerminatedString(in, target)
}

// AttributeType is the type name of an EXR header attribute, such as "box2i".
//
// In a file, it is stored as a null-terminated string right after the
// attribute name. It determines how the attribute value is encoded.
type AttributeType string

// Type names of the attributes that every EXR header must contain.
const (
	// AttributeTypeChannelList is the type of a list of channel descriptions.
	AttributeTypeChannelList AttributeType = "chlist"

	// AttributeTypeCompression is the type of a single-byte compression
	// method.
	AttributeTypeCompression AttributeType = "compression"

	// AttributeTypeBox2i is the type of an integer box, stored as four int32
	// values: xMin, yMin, xMax, and yMax, with the maximums inclusive.
	AttributeTypeBox2i AttributeType = "box2i"

	// AttributeTypeLineOrder is the type of a single-byte line order.
	AttributeTypeLineOrder AttributeType = "lineOrder"

	// AttributeTypeFloat is the type of a single 32-bit float.
	AttributeTypeFloat AttributeType = "float"

	// AttributeTypeV2f is the type of a 2D vector of two 32-bit floats.
	AttributeTypeV2f AttributeType = "v2f"
)

// ReadAttributeType reads a null-terminated attribute type name from in into
// target. The terminating null byte is consumed but is not part of the type
// name.
//
// The length is not limited, so a missing terminator causes the rest of in to
// be read. If in ends before the terminator, an error is returned.
func ReadAttributeType(in gblob.TypedReader, target *AttributeType) error {
	return ReadNullTerminatedString(in, target)
}
