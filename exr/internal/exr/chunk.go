package exr

import (
	"fmt"
)

// ChunkCount returns the number of chunks that hold the scan lines of
// dataWindow when they are compressed with compression. Each chunk holds
// compression.LineCount() scan lines, except possibly the last one, which
// holds the rest.
//
// It returns 0 for an empty data window. It panics if compression is not one
// of the known compression methods.
func ChunkCount(dataWindow Box2i, compression Compression) int {
	lineCount := compression.LineCount()
	return (dataWindow.Height() - 1 + lineCount) / lineCount
}

// ReadOffsets reads the offset table that follows the header of a
// single-part scan line image: chunkCount little-endian uint64 values, each
// the position of a chunk counted in bytes from the start of the file. The
// offsets are checked and then discarded.
//
// The offsets must not decrease, which holds for images whose line order is
// LineOrderIncreasingY. Equal offsets are accepted.
//
// An error is returned if an offset is smaller than the one before it, or if
// in ends before the whole table is read.
func ReadOffsets(in *Input, chunkCount int) error {
	var lastOffset uint64
	for range chunkCount {
		offset, err := in.ReadUint64()
		if err != nil {
			return fmt.Errorf("reading offset: %w", err)
		}
		if offset < lastOffset {
			return fmt.Errorf("non-incrementing chunk offsets")
		}
		lastOffset = offset
	}
	return nil
}
