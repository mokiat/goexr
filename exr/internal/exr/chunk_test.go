package exr_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("Chunk", func() {

	Describe("ChunkCount", func() {
		// window returns a data window that holds height scan lines.
		window := func(yMin, height int32) exr.Box2i {
			return exr.Box2i{XMin: 0, YMin: yMin, XMax: 99, YMax: yMin + height - 1}
		}

		DescribeTable("rounds the scan line count up to whole chunks",
			func(dataWindow exr.Box2i, compression exr.Compression, expected int) {
				Expect(exr.ChunkCount(dataWindow, compression)).To(Equal(expected))
			},
			Entry("one line per chunk", window(0, 10), exr.CompressionNone, 10),
			Entry("single line, 16 per chunk", window(0, 1), exr.CompressionZIP, 1),
			Entry("one line short of a chunk", window(0, 15), exr.CompressionZIP, 1),
			Entry("exactly one chunk", window(0, 16), exr.CompressionZIP, 1),
			Entry("one line past a chunk", window(0, 17), exr.CompressionZIP, 2),
			Entry("exactly two chunks", window(0, 32), exr.CompressionZIP, 2),
			Entry("32 lines per chunk", window(0, 1080), exr.CompressionPIZ, 34),
			Entry("negative minimum y", window(-20, 40), exr.CompressionZIP, 3),
			Entry("empty window", window(0, 0), exr.CompressionZIP, 0),
			Entry("inverted window", exr.Box2i{YMin: 10, YMax: -10}, exr.CompressionZIP, 0),
		)

		It("does not overflow for the tallest possible window", func() {
			if math.MaxInt == math.MaxInt32 {
				Skip("int is 32 bits on this platform")
			}
			dataWindow := exr.Box2i{YMin: math.MinInt32, YMax: math.MaxInt32}
			Expect(exr.ChunkCount(dataWindow, exr.CompressionNone)).To(Equal(1 << 32))
			Expect(exr.ChunkCount(dataWindow, exr.CompressionZIP)).To(Equal(1 << 28))
		})

		It("panics for an unknown compression", func() {
			Expect(func() {
				exr.ChunkCount(window(0, 10), exr.Compression(8))
			}).To(Panic())
		})
	})

	Describe("ReadOffsets", func() {
		// offsetBytes encodes an offset table.
		offsetBytes := func(offsets ...uint64) []byte {
			var data []byte
			for _, offset := range offsets {
				data = binary.LittleEndian.AppendUint64(data, offset)
			}
			return data
		}

		var (
			in         *bytes.Reader
			chunkCount int
			err        error
		)

		JustBeforeEach(func() {
			err = exr.ReadOffsets(exr.InputFromReader(in), chunkCount)
		})

		When("the input holds increasing offsets followed by more data", func() {
			BeforeEach(func() {
				chunkCount = 3
				in = bytes.NewReader(append(offsetBytes(400, 0x1_0000_0000, 0x1_0000_0100), 0x63, 0x68))
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("consumes only the table", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
			})
		})

		When("two offsets are equal", func() {
			BeforeEach(func() {
				chunkCount = 2
				in = bytes.NewReader(offsetBytes(400, 400))
			})

			It("accepts them", func() {
				Expect(err).ToNot(HaveOccurred())
			})
		})

		When("an offset is smaller than the one before it", func() {
			BeforeEach(func() {
				chunkCount = 3
				in = bytes.NewReader(offsetBytes(400, 800, 600))
			})

			It("returns an error", func() {
				Expect(err).To(MatchError("non-incrementing chunk offsets"))
			})
		})

		When("the chunk count is zero", func() {
			BeforeEach(func() {
				chunkCount = 0
				in = bytes.NewReader([]byte{0x63, 0x68})
			})

			It("reads nothing", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(in.Len()).To(Equal(2))
			})
		})

		When("the input holds fewer offsets than the chunk count", func() {
			BeforeEach(func() {
				chunkCount = 3
				in = bytes.NewReader(offsetBytes(400, 800))
			})

			It("returns io.EOF", func() {
				Expect(err).To(MatchError(io.EOF))
			})
		})

		When("the input ends within an offset", func() {
			BeforeEach(func() {
				chunkCount = 2
				data := offsetBytes(400, 800)
				in = bytes.NewReader(data[:len(data)-1])
			})

			It("returns io.ErrUnexpectedEOF", func() {
				Expect(err).To(MatchError(io.ErrUnexpectedEOF))
			})
		})
	})
})
