package exr

import (
	"fmt"
)

// Header holds the header attributes of a single-part EXR image that this
// package uses to decode it. Other attributes are not kept.
type Header struct {

	// Channels is the value of the channels attribute.
	Channels ChannelList

	// Compression is the value of the compression attribute.
	Compression Compression

	// DataWindow is the value of the dataWindow attribute: the bounds of the
	// pixels stored in the file.
	DataWindow Box2i

	// DisplayWindow is the value of the displayWindow attribute: the bounds
	// of the image as it should be displayed.
	DisplayWindow Box2i

	// LineOrder is the value of the lineOrder attribute.
	LineOrder LineOrder
}

// ReadFrom reads header attributes from in into h until it reads an empty
// attribute name, which ends the header and is consumed.
//
// Each attribute is stored as its name, its type name, its value size as an
// int32 and its value. The channels, compression, dataWindow, displayWindow
// and lineOrder attributes are decoded into h. All other attributes are
// skipped, as are any bytes that a known value leaves unused within its size.
//
// An error is returned if:
//   - in ends before the end of the header;
//   - an attribute size is negative;
//   - a known attribute has an unexpected type, appears more than once or
//     cannot be decoded, or its value uses more bytes than its size;
//   - any of the known attributes is missing.
//
// On error, h may be partially overwritten.
func (h *Header) ReadFrom(in *Input) error {
	var (
		hasChannels      bool
		hasCompression   bool
		hasDataWindow    bool
		hasDisplayWindow bool
		hasLineOrder     bool
	)

	for {
		var attributeName AttributeName
		if err := attributeName.ReadFrom(in); err != nil {
			return fmt.Errorf("reading attribute name: %w", err)
		}
		if attributeName == "" {
			break
		}

		var attributeType AttributeType
		if err := attributeType.ReadFrom(in); err != nil {
			return fmt.Errorf("reading attribute type: %w", err)
		}

		attributeSize, err := in.ReadInt32()
		if err != nil {
			return fmt.Errorf("reading attribute size: %w", err)
		}
		if attributeSize < 0 {
			return fmt.Errorf("negative attribute size")
		}

		inOffset := in.Offset()

		switch attributeName {
		case AttributeNameChannels:
			if hasChannels {
				return fmt.Errorf("duplicate channels attribute")
			}
			hasChannels = true
			if attributeType != AttributeTypeChannelList {
				return fmt.Errorf("incorrect channels attribute type %q", attributeType)
			}
			if err := h.Channels.ReadFrom(in); err != nil {
				return fmt.Errorf("reading channels: %w", err)
			}

		case AttributeNameCompression:
			if hasCompression {
				return fmt.Errorf("duplicate compression attribute")
			}
			hasCompression = true
			if attributeType != AttributeTypeCompression {
				return fmt.Errorf("incorrect compression attribute type %q", attributeType)
			}
			if err := h.Compression.ReadFrom(in); err != nil {
				return fmt.Errorf("reading compression: %w", err)
			}

		case AttributeNameDataWindow:
			if hasDataWindow {
				return fmt.Errorf("duplicate data window attribute")
			}
			hasDataWindow = true
			if attributeType != AttributeTypeBox2i {
				return fmt.Errorf("incorrect data window attribute type %q", attributeType)
			}
			if err := h.DataWindow.ReadFrom(in); err != nil {
				return fmt.Errorf("reading data window: %w", err)
			}

		case AttributeNameDisplayWindow:
			if hasDisplayWindow {
				return fmt.Errorf("duplicate display window attribute")
			}
			hasDisplayWindow = true
			if attributeType != AttributeTypeBox2i {
				return fmt.Errorf("incorrect display window attribute type %q", attributeType)
			}
			if err := h.DisplayWindow.ReadFrom(in); err != nil {
				return fmt.Errorf("reading display window: %w", err)
			}

		case AttributeNameLineOrder:
			if hasLineOrder {
				return fmt.Errorf("duplicate line order attribute")
			}
			hasLineOrder = true
			if attributeType != AttributeTypeLineOrder {
				return fmt.Errorf("incorrect line order attribute type %q", attributeType)
			}
			if err := h.LineOrder.ReadFrom(in); err != nil {
				return fmt.Errorf("reading line order: %w", err)
			}

		default:
			// Skip unknown / unnecessary attributes
		}

		consumed := in.Offset() - inOffset
		remaining := int64(attributeSize) - consumed
		if remaining < 0 {
			return fmt.Errorf("negative remaining bytes: %d", remaining)
		}
		if err := in.SkipBytes(remaining); err != nil {
			return fmt.Errorf("skipping bytes: %w", err)
		}
	}

	switch {
	case !hasChannels:
		return fmt.Errorf("missing channels")
	case !hasCompression:
		return fmt.Errorf("missing compression")
	case !hasDataWindow:
		return fmt.Errorf("missing data window")
	case !hasDisplayWindow:
		return fmt.Errorf("missing display window")
	case !hasLineOrder:
		return fmt.Errorf("missing line order")
	}

	return nil
}
