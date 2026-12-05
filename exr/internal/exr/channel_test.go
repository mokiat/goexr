package exr_test

import (
	"bytes"
	"encoding/binary"
	"io"

	"github.com/mokiat/gblob"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

// channelBytes encodes a channel description the way it is stored in the
// channels header attribute.
func channelBytes(name string, pixelType int32, linear byte, xSampling, ySampling int32) []byte {
	data := append([]byte(name), 0x00)
	data = binary.LittleEndian.AppendUint32(data, uint32(pixelType))
	data = append(data, linear, 0x00, 0x00, 0x00)
	data = binary.LittleEndian.AppendUint32(data, uint32(xSampling))
	data = binary.LittleEndian.AppendUint32(data, uint32(ySampling))
	return data
}

var _ = Describe("Channel", func() {

	Describe("PixelType.ReadFrom", func() {
		var (
			in        *bytes.Reader
			pixelType exr.PixelType
			err       error
		)

		JustBeforeEach(func() {
			pixelType = exr.PixelType(-1)
			err = pixelType.ReadFrom(gblob.NewLittleEndianReader(in))
		})

		When("the input holds a known pixel type followed by more data", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x01, 0x00, 0x00, 0x00, 0x63, 0x68})
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the pixel type", func() {
				Expect(pixelType).To(Equal(exr.PixelTypeHalf))
			})

			It("consumes only four bytes", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
			})
		})

		When("the input holds an unknown pixel type", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x00, 0x01, 0x00, 0x00})
			})

			It("reads it in little-endian order without validating", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(pixelType).To(Equal(exr.PixelType(256)))
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns io.EOF", func() {
				Expect(err).To(MatchError(io.EOF))
			})

			It("leaves the target unchanged", func() {
				Expect(pixelType).To(Equal(exr.PixelType(-1)))
			})
		})

		When("the input is shorter than four bytes", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x01, 0x00})
			})

			It("returns io.ErrUnexpectedEOF", func() {
				Expect(err).To(MatchError(io.ErrUnexpectedEOF))
			})

			It("leaves the target unchanged", func() {
				Expect(pixelType).To(Equal(exr.PixelType(-1)))
			})
		})
	})

	Describe("PixelType.String", func() {
		DescribeTable("returns the name from the EXR specification",
			func(pixelType exr.PixelType, expected string) {
				Expect(pixelType.String()).To(Equal(expected))
			},
			Entry("uint", exr.PixelTypeUint, "UINT"),
			Entry("half", exr.PixelTypeHalf, "HALF"),
			Entry("float", exr.PixelTypeFloat, "FLOAT"),
			Entry("first unknown value", exr.PixelType(3), "UNKNOWN(3)"),
			Entry("negative value", exr.PixelType(-1), "UNKNOWN(-1)"),
		)
	})

	Describe("Channel.ReadFrom", func() {
		var (
			in      *bytes.Reader
			channel exr.Channel
			err     error
		)

		JustBeforeEach(func() {
			channel = exr.Channel{
				Name:      "unchanged",
				PixelType: exr.PixelType(-1),
				Linear:    true,
				XSampling: -1,
				YSampling: -1,
			}
			err = channel.ReadFrom(gblob.NewLittleEndianReader(in))
		})

		When("the input holds a channel followed by more data", func() {
			BeforeEach(func() {
				data := channelBytes("R", int32(exr.PixelTypeHalf), 0, 1, 2)
				in = bytes.NewReader(append(data, 'G', 0x00))
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads all fields", func() {
				Expect(channel).To(Equal(exr.Channel{
					Name:      "R",
					PixelType: exr.PixelTypeHalf,
					Linear:    false,
					XSampling: 1,
					YSampling: 2,
				}))
			})

			It("consumes only the channel", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{'G', 0x00}))
			})
		})

		When("the reserved bytes are not zero", func() {
			BeforeEach(func() {
				data := channelBytes("B", int32(exr.PixelTypeUint), 1, 4, 4)
				data[len("B\x00")+5] = 0xFF
				data[len("B\x00")+6] = 0xFF
				data[len("B\x00")+7] = 0xFF
				in = bytes.NewReader(data)
			})

			It("ignores them", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(channel).To(Equal(exr.Channel{
					Name:      "B",
					PixelType: exr.PixelTypeUint,
					Linear:    true,
					XSampling: 4,
					YSampling: 4,
				}))
			})
		})

		When("the input starts with a null byte", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x00, 0x63})
			})

			It("reads an empty name, which marks the end of a channel list", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(channel.Name).To(BeEmpty())
			})

			It("leaves the other fields unchanged", func() {
				Expect(channel.PixelType).To(Equal(exr.PixelType(-1)))
				Expect(channel.Linear).To(BeTrue())
				Expect(channel.XSampling).To(Equal(int32(-1)))
				Expect(channel.YSampling).To(Equal(int32(-1)))
			})

			It("consumes only the null byte", func() {
				Expect(in.Len()).To(Equal(1))
			})
		})
	})

	// These tables build their own input for each entry, so they must not
	// share the container above, whose JustBeforeEach reads from in.
	Describe("Channel.ReadFrom with an input per entry", func() {
		DescribeTable("reads any non-zero linear byte as true",
			func(linear byte, expected bool) {
				data := channelBytes("Y", int32(exr.PixelTypeFloat), linear, 1, 1)
				var channel exr.Channel
				Expect(channel.ReadFrom(gblob.NewLittleEndianReader(bytes.NewReader(data)))).To(Succeed())
				Expect(channel.Linear).To(Equal(expected))
			},
			Entry("zero", byte(0x00), false),
			Entry("one", byte(0x01), true),
			Entry("other value", byte(0x80), true),
		)

		DescribeTable("returns an error when the input ends early",
			func(length int) {
				data := channelBytes("R", int32(exr.PixelTypeHalf), 0, 1, 1)
				var channel exr.Channel
				err := channel.ReadFrom(gblob.NewLittleEndianReader(bytes.NewReader(data[:length])))
				Expect(err).To(HaveOccurred())
			},
			Entry("empty input", 0),
			Entry("within the name", 1),
			Entry("within the pixel type", 4),
			Entry("before the linear flag", 6),
			Entry("within the reserved bytes", 8),
			Entry("within the x sampling", 12),
			Entry("within the y sampling", 17),
		)
	})

	Describe("ChannelList.ReadFrom", func() {
		var (
			in   *bytes.Reader
			list exr.ChannelList
			err  error
		)

		JustBeforeEach(func() {
			list = exr.ChannelList{{Name: "unchanged"}}
			err = list.ReadFrom(gblob.NewLittleEndianReader(in))
		})

		When("the input holds channels and a terminator followed by more data", func() {
			BeforeEach(func() {
				var data []byte
				data = append(data, channelBytes("B", int32(exr.PixelTypeHalf), 0, 1, 1)...)
				data = append(data, channelBytes("G", int32(exr.PixelTypeFloat), 1, 1, 1)...)
				data = append(data, channelBytes("R", int32(exr.PixelTypeUint), 0, 2, 2)...)
				data = append(data, 0x00, 0x63, 0x68)
				in = bytes.NewReader(data)
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the channels in order", func() {
				Expect(list).To(Equal(exr.ChannelList{
					{Name: "B", PixelType: exr.PixelTypeHalf, Linear: false, XSampling: 1, YSampling: 1},
					{Name: "G", PixelType: exr.PixelTypeFloat, Linear: true, XSampling: 1, YSampling: 1},
					{Name: "R", PixelType: exr.PixelTypeUint, Linear: false, XSampling: 2, YSampling: 2},
				}))
			})

			It("consumes the terminator and nothing past it", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
			})
		})

		When("the input holds only the terminator", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x00})
			})

			It("reads an empty list", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(list).To(BeEmpty())
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns an error", func() {
				Expect(err).To(MatchError(io.EOF))
			})

			It("leaves the target unchanged", func() {
				Expect(list).To(Equal(exr.ChannelList{{Name: "unchanged"}}))
			})
		})

		When("the input ends before the terminator", func() {
			BeforeEach(func() {
				in = bytes.NewReader(channelBytes("R", int32(exr.PixelTypeHalf), 0, 1, 1))
			})

			It("returns an error", func() {
				Expect(err).To(MatchError(io.EOF))
			})

			It("leaves the target unchanged", func() {
				Expect(list).To(Equal(exr.ChannelList{{Name: "unchanged"}}))
			})
		})

		When("the input ends within a channel", func() {
			BeforeEach(func() {
				data := channelBytes("R", int32(exr.PixelTypeHalf), 0, 1, 1)
				in = bytes.NewReader(data[:len(data)-1])
			})

			It("returns an error", func() {
				Expect(err).To(HaveOccurred())
			})

			It("leaves the target unchanged", func() {
				Expect(list).To(Equal(exr.ChannelList{{Name: "unchanged"}}))
			})
		})
	})
})
