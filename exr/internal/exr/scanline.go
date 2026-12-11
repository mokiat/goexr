package exr

import (
	"bytes"
	"fmt"
)

func ReadScanLineBlock(in *Input, dataWindow Box2i, compression Compression, decompressor Decompressor, dataChannels []PixelData) error {
	yCoordinate, err := in.ReadInt32()
	if err != nil {
		return fmt.Errorf("reading block y coordinate: %w", err)
	}

	if yCoordinate < dataWindow.YMin || yCoordinate > dataWindow.YMax {
		return fmt.Errorf("block y coordinate (%d) outside data window", yCoordinate)
	}
	blockHeight := min(compression.LineCount(), int(dataWindow.YMax)-int(yCoordinate)+1)

	dataSize, err := in.ReadInt32()
	if err != nil {
		return fmt.Errorf("reading block data size: %w", err)
	}

	var uncompressedSize int
	for _, dataChannel := range dataChannels {
		uncompressedSize += dataChannel.LineSize()
	}
	uncompressedSize *= blockHeight

	if dataSize < 0 || int(dataSize) > uncompressedSize {
		return fmt.Errorf("invalid block data size %d (uncompressed %d)", dataSize, uncompressedSize)
	}

	data := make([]byte, dataSize)
	if err := in.ReadBytes(data); err != nil {
		return fmt.Errorf("reading block data: %w", err)
	}

	if (compression != CompressionNone) && (uncompressedSize > int(dataSize)) {
		if data, err = decompressor.Decompress(data); err != nil {
			return fmt.Errorf("decompressing block data: %w", err)
		}
		if len(data) != uncompressedSize {
			return fmt.Errorf("decompressed size %d does not match expected %d", len(data), uncompressedSize)
		}
	}

	dataReader := bytes.NewReader(data)
	for y := int(yCoordinate); y < int(yCoordinate)+blockHeight; y++ {
		for _, dataChannel := range dataChannels {
			if err := dataChannel.ReadLine(dataReader, y); err != nil {
				return fmt.Errorf("reading scan line: %w", err)
			}
		}
	}

	return nil
}
