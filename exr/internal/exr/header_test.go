package exr_test

import (
	"bytes"
	"encoding/binary"
	"io"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("Header", func() {

	// attributeBytesWithSize encodes a header attribute with an explicit
	// size, which need not match the length of the value.
	attributeBytesWithSize := func(name, attributeType string, size int32, value []byte) []byte {
		data := append([]byte(name), 0x00)
		data = append(data, attributeType...)
		data = append(data, 0x00)
		data = binary.LittleEndian.AppendUint32(data, uint32(size))
		return append(data, value...)
	}

	// attributeBytes encodes a header attribute whose size matches its value.
	attributeBytes := func(name, attributeType string, value []byte) []byte {
		return attributeBytesWithSize(name, attributeType, int32(len(value)), value)
	}

	// headerBytes encodes a header made of the specified attributes,
	// followed by the terminating null byte.
	headerBytes := func(attributes ...[]byte) []byte {
		var data []byte
		for _, attribute := range attributes {
			data = append(data, attribute...)
		}
		return append(data, 0x00)
	}

	// These fixtures are created once, when the spec tree is built, and are
	// shared by all specs, which must only read them.
	var (
		channelsAttribute = attributeBytes("channels", "chlist", append(
			append(
				channelBytes("G", int32(exr.PixelTypeHalf), 0, 1, 1),
				channelBytes("R", int32(exr.PixelTypeFloat), 1, 2, 2)...,
			), 0x00,
		))
		compressionAttribute   = attributeBytes("compression", "compression", []byte{byte(exr.CompressionZIP)})
		dataWindowAttribute    = attributeBytes("dataWindow", "box2i", boxBytes(-1, -2, 64, 32))
		displayWindowAttribute = attributeBytes("displayWindow", "box2i", boxBytes(0, 0, 63, 31))
		lineOrderAttribute     = attributeBytes("lineOrder", "lineOrder", []byte{byte(exr.LineOrderDecreasingY)})

		expectedHeader = exr.Header{
			Channels: exr.ChannelList{
				{Name: "G", PixelType: exr.PixelTypeHalf, Linear: false, XSampling: 1, YSampling: 1},
				{Name: "R", PixelType: exr.PixelTypeFloat, Linear: true, XSampling: 2, YSampling: 2},
			},
			Compression:   exr.CompressionZIP,
			DataWindow:    exr.Box2i{XMin: -1, YMin: -2, XMax: 64, YMax: 32},
			DisplayWindow: exr.Box2i{XMin: 0, YMin: 0, XMax: 63, YMax: 31},
			LineOrder:     exr.LineOrderDecreasingY,
		}
	)

	Describe("ReadFrom", func() {
		var (
			in     *bytes.Reader
			header exr.Header
			err    error
		)

		JustBeforeEach(func() {
			header = exr.Header{}
			err = header.ReadFrom(exr.InputFromReader(in))
		})

		When("the input holds all required attributes followed by more data", func() {
			BeforeEach(func() {
				data := headerBytes(
					channelsAttribute,
					compressionAttribute,
					dataWindowAttribute,
					displayWindowAttribute,
					lineOrderAttribute,
				)
				in = bytes.NewReader(append(data, 0x63, 0x68))
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads all attributes", func() {
				Expect(header).To(Equal(expectedHeader))
			})

			It("consumes the terminator and nothing past it", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
			})
		})

		When("the attributes are in a different order", func() {
			BeforeEach(func() {
				in = bytes.NewReader(headerBytes(
					lineOrderAttribute,
					displayWindowAttribute,
					compressionAttribute,
					channelsAttribute,
					dataWindowAttribute,
				))
			})

			It("reads all attributes", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(header).To(Equal(expectedHeader))
			})
		})

		When("the header holds other attributes", func() {
			BeforeEach(func() {
				in = bytes.NewReader(headerBytes(
					attributeBytes("owner", "string", []byte("someone")),
					channelsAttribute,
					attributeBytes("pixelAspectRatio", "float", []byte{0x00, 0x00, 0x80, 0x3F}),
					compressionAttribute,
					dataWindowAttribute,
					attributeBytes("comments", "string", nil),
					displayWindowAttribute,
					lineOrderAttribute,
					attributeBytes("custom", "opaque", bytes.Repeat([]byte{0x00}, 1000)),
				))
			})

			It("skips them", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(header).To(Equal(expectedHeader))
			})

			It("consumes the whole header", func() {
				Expect(in.Len()).To(BeZero())
			})
		})

		When("a known attribute size is larger than its value needs", func() {
			BeforeEach(func() {
				in = bytes.NewReader(headerBytes(
					channelsAttribute,
					attributeBytesWithSize("compression", "compression", 3, []byte{byte(exr.CompressionZIP), 0xFF, 0xFF}),
					dataWindowAttribute,
					displayWindowAttribute,
					lineOrderAttribute,
				))
			})

			It("skips the unused bytes", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(header).To(Equal(expectedHeader))
			})
		})

		When("a known attribute value uses more bytes than its size", func() {
			BeforeEach(func() {
				in = bytes.NewReader(headerBytes(
					channelsAttribute,
					compressionAttribute,
					attributeBytesWithSize("dataWindow", "box2i", 8, boxBytes(-1, -2, 64, 32)),
					displayWindowAttribute,
					lineOrderAttribute,
				))
			})

			It("returns an error", func() {
				Expect(err).To(MatchError(ContainSubstring("negative remaining bytes")))
			})
		})

		When("an attribute size is negative", func() {
			BeforeEach(func() {
				in = bytes.NewReader(headerBytes(
					attributeBytesWithSize("owner", "string", -1, nil),
				))
			})

			It("returns an error", func() {
				Expect(err).To(MatchError(ContainSubstring("negative attribute size")))
			})
		})

		When("the header holds only the terminator", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x00})
			})

			It("returns an error for the first missing attribute", func() {
				Expect(err).To(MatchError(ContainSubstring("missing channels")))
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns io.EOF", func() {
				Expect(err).To(MatchError(io.EOF))
			})
		})
	})

	// These tables build their own input for each entry, so they must not
	// share the container above, whose JustBeforeEach reads from in.
	Describe("ReadFrom with an input per entry", func() {
		readHeader := func(data []byte) error {
			var header exr.Header
			return header.ReadFrom(exr.InputFromReader(bytes.NewReader(data)))
		}

		allAttributes := func() [][]byte {
			return [][]byte{
				channelsAttribute,
				compressionAttribute,
				dataWindowAttribute,
				displayWindowAttribute,
				lineOrderAttribute,
			}
		}

		DescribeTable("returns an error when a required attribute is missing",
			func(index int, message string) {
				attributes := allAttributes()
				attributes = append(attributes[:index], attributes[index+1:]...)
				Expect(readHeader(headerBytes(attributes...))).To(MatchError(message))
			},
			Entry("channels", 0, "missing channels"),
			Entry("compression", 1, "missing compression"),
			Entry("dataWindow", 2, "missing data window"),
			Entry("displayWindow", 3, "missing display window"),
			Entry("lineOrder", 4, "missing line order"),
		)

		DescribeTable("returns an error when a known attribute repeats",
			func(index int, message string) {
				attributes := append(allAttributes(), allAttributes()[index])
				Expect(readHeader(headerBytes(attributes...))).To(MatchError(message))
			},
			Entry("channels", 0, "duplicate channels attribute"),
			Entry("compression", 1, "duplicate compression attribute"),
			Entry("dataWindow", 2, "duplicate data window attribute"),
			Entry("displayWindow", 3, "duplicate display window attribute"),
			Entry("lineOrder", 4, "duplicate line order attribute"),
		)

		DescribeTable("returns an error when a known attribute has another type",
			func(index int, name, message string) {
				attributes := allAttributes()
				attributes[index] = attributeBytes(name, "int", []byte{0x00, 0x00, 0x00, 0x00})
				Expect(readHeader(headerBytes(attributes...))).To(MatchError(message))
			},
			Entry("channels", 0, "channels", `incorrect channels attribute type "int"`),
			Entry("compression", 1, "compression", `incorrect compression attribute type "int"`),
			Entry("dataWindow", 2, "dataWindow", `incorrect data window attribute type "int"`),
			Entry("displayWindow", 3, "displayWindow", `incorrect display window attribute type "int"`),
			Entry("lineOrder", 4, "lineOrder", `incorrect line order attribute type "int"`),
		)

		DescribeTable("returns an error when the input ends within a known attribute value",
			func(index int, name, attributeType, message string) {
				var data []byte
				for _, attribute := range allAttributes()[:index] {
					data = append(data, attribute...)
				}
				data = append(data, attributeBytesWithSize(name, attributeType, 64, nil)...)
				err := readHeader(data)
				Expect(err).To(MatchError(ContainSubstring(message)))
				Expect(err).To(MatchError(io.EOF))
			},
			Entry("channels", 0, "channels", "chlist", "reading channels"),
			Entry("compression", 1, "compression", "compression", "reading compression"),
			Entry("dataWindow", 2, "dataWindow", "box2i", "reading data window"),
			Entry("displayWindow", 3, "displayWindow", "box2i", "reading display window"),
			Entry("lineOrder", 4, "lineOrder", "lineOrder", "reading line order"),
		)

		DescribeTable("returns an error when the input ends early",
			func(length int, message string) {
				data := headerBytes(allAttributes()...)
				Expect(readHeader(data[:length])).To(MatchError(ContainSubstring(message)))
			},
			Entry("within an attribute name", 3, "reading attribute name"),
			Entry("within an attribute type", len("channels\x00ch"), "reading attribute type"),
			Entry("within an attribute size", len("channels\x00chlist\x00")+2, "reading attribute size"),
			Entry("before the terminator", len(headerBytes(allAttributes()...))-1, "reading attribute name"),
		)
	})
})
