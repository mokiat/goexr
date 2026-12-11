package exr

import (
	"fmt"
)

// PixelType is the data type of the samples in an image channel. It is
// stored as a little-endian int32.
type PixelType int32

const (
	// PixelTypeUint means that samples are 32-bit unsigned integers.
	PixelTypeUint PixelType = 0

	// PixelTypeHalf means that samples are 16-bit floats.
	PixelTypeHalf PixelType = 1

	// PixelTypeFloat means that samples are 32-bit floats.
	PixelTypeFloat PixelType = 2
)

// ReadFrom reads a little-endian int32 from in into t.
//
// The value is not validated, so it can be outside the known pixel types.
// If in holds fewer than four bytes, an error is returned and t is left
// unchanged.
func (t *PixelType) ReadFrom(in *Input) error {
	value, err := in.ReadInt32()
	if err != nil {
		return err
	}
	*t = PixelType(value)
	return nil
}

// String returns the name of t as it appears in the EXR specification, such
// as "HALF", or "UNKNOWN(n)" for a value n that is not a known pixel type.
func (t PixelType) String() string {
	switch t {
	case PixelTypeUint:
		return "UINT"
	case PixelTypeHalf:
		return "HALF"
	case PixelTypeFloat:
		return "FLOAT"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", t)
	}
}

// Names that OpenEXR uses by convention for the channels of an RGBA image.
//
// Names are case sensitive. Channels in a layer carry the layer name as a
// prefix, such as "diffuse.R", and so do not match these names.
const (
	// ChannelNameRed is the name of the red channel.
	ChannelNameRed = "R"

	// ChannelNameGreen is the name of the green channel.
	ChannelNameGreen = "G"

	// ChannelNameBlue is the name of the blue channel.
	ChannelNameBlue = "B"

	// ChannelNameAlpha is the name of the alpha channel. By OpenEXR
	// convention, the red, green and blue samples of an image with alpha are
	// premultiplied by it.
	ChannelNameAlpha = "A"
)

// Channel describes one channel of an EXR image, as stored in the channels
// header attribute.
type Channel struct {

	// Name is the name of the channel, such as "R" or "A".
	Name string

	// PixelType is the data type of the channel samples.
	PixelType PixelType

	// Linear is a hint that the samples are perceptually linear, so lossy
	// compression may treat them as such.
	Linear bool

	// XSampling is the horizontal distance, in pixels, between two samples
	// of the channel. It is 1 for a channel that is not subsampled.
	XSampling int32

	// YSampling is the vertical distance, in pixels, between two samples
	// of the channel. It is 1 for a channel that is not subsampled.
	YSampling int32
}

// ReadFrom reads a channel description from in into c.
//
// It first reads the null-terminated name. If the name is empty, the end of
// a channel list was reached: ReadFrom returns without reading anything
// else, and the other fields of c are left as they were. Otherwise it reads
// the pixel type (int32), the linear flag (one byte, true if not zero),
// three reserved bytes, which are skipped, and the x and y sampling (int32
// each).
//
// If in ends early, an error is returned and c may be partially
// overwritten.
func (c *Channel) ReadFrom(in *Input) error {
	name, err := in.ReadNullTerminatedString()
	if err != nil {
		return fmt.Errorf("reading name: %w", err)
	}
	c.Name = name
	if name == "" {
		return nil
	}
	if err := c.PixelType.ReadFrom(in); err != nil {
		return fmt.Errorf("reading pixel type: %w", err)
	}
	if value, err := in.ReadUint8(); err != nil {
		return fmt.Errorf("reading linear: %w", err)
	} else {
		c.Linear = value != 0
	}
	if err := in.SkipBytes(3); err != nil {
		return fmt.Errorf("skipping reserved: %w", err)
	}
	if value, err := in.ReadInt32(); err != nil {
		return fmt.Errorf("reading x sampling: %w", err)
	} else {
		c.XSampling = value
	}
	if value, err := in.ReadInt32(); err != nil {
		return fmt.Errorf("reading y sampling: %w", err)
	} else {
		c.YSampling = value
	}
	return nil
}

// ChannelList is the value of the channels header attribute: the channels
// of an EXR image, in the order in which they are stored in the file.
type ChannelList []Channel

// ReadFrom reads channel descriptions from in into l until it reads an
// empty channel name, which ends the list and is consumed. A list that holds
// only the terminator is read as an empty list.
//
// If in ends before the terminator, an error is returned and l is left
// unchanged.
func (l *ChannelList) ReadFrom(in *Input) error {
	var channels []Channel
	for {
		var channel Channel
		if err := channel.ReadFrom(in); err != nil {
			return fmt.Errorf("reading channel: %w", err)
		}
		if channel.Name == "" {
			break
		}
		channels = append(channels, channel)
	}
	*l = ChannelList(channels)
	return nil
}
