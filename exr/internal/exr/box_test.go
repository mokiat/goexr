package exr_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"

	"github.com/mokiat/gblob"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

// boxBytes encodes a box the way it is stored in a box2i header attribute.
func boxBytes(xMin, yMin, xMax, yMax int32) []byte {
	var data []byte
	data = binary.LittleEndian.AppendUint32(data, uint32(xMin))
	data = binary.LittleEndian.AppendUint32(data, uint32(yMin))
	data = binary.LittleEndian.AppendUint32(data, uint32(xMax))
	data = binary.LittleEndian.AppendUint32(data, uint32(yMax))
	return data
}

var _ = Describe("Box2i", func() {

	Describe("ReadFrom", func() {
		var (
			in  *bytes.Reader
			box exr.Box2i
			err error
		)

		JustBeforeEach(func() {
			box = exr.Box2i{XMin: 111, YMin: 222, XMax: 333, YMax: 444}
			err = box.ReadFrom(gblob.NewLittleEndianReader(in))
		})

		When("the input holds a box followed by more data", func() {
			BeforeEach(func() {
				in = bytes.NewReader(append(boxBytes(-10, -20, 1919, 1079), 0x63, 0x68))
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the fields in order", func() {
				Expect(box).To(Equal(exr.Box2i{XMin: -10, YMin: -20, XMax: 1919, YMax: 1079}))
			})

			It("consumes only the sixteen bytes", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
			})
		})

		When("the maximums are smaller than the minimums", func() {
			BeforeEach(func() {
				in = bytes.NewReader(boxBytes(5, 5, 0, 0))
			})

			It("reads them without validating", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(box).To(Equal(exr.Box2i{XMin: 5, YMin: 5, XMax: 0, YMax: 0}))
			})
		})

		When("the input is empty", func() {
			BeforeEach(func() {
				in = bytes.NewReader(nil)
			})

			It("returns io.EOF, naming the first field", func() {
				Expect(err).To(MatchError(io.EOF))
				Expect(err).To(MatchError(ContainSubstring("min x")))
			})

			It("leaves the target unchanged", func() {
				Expect(box).To(Equal(exr.Box2i{XMin: 111, YMin: 222, XMax: 333, YMax: 444}))
			})
		})
	})

	// This table builds its own input for each entry, so it must not share
	// the container above, whose JustBeforeEach reads from in.
	Describe("ReadFrom with an input per entry", func() {
		DescribeTable("returns an error naming the field when the input ends early",
			func(length int, field string, expected exr.Box2i) {
				data := boxBytes(1, 2, 3, 4)
				box := exr.Box2i{XMin: 111, YMin: 222, XMax: 333, YMax: 444}
				err := box.ReadFrom(gblob.NewLittleEndianReader(bytes.NewReader(data[:length])))
				Expect(err).To(MatchError(ContainSubstring(field)))
				Expect(box).To(Equal(expected))
			},
			Entry("within min x", 2, "min x", exr.Box2i{XMin: 111, YMin: 222, XMax: 333, YMax: 444}),
			Entry("before min y", 4, "min y", exr.Box2i{XMin: 1, YMin: 222, XMax: 333, YMax: 444}),
			Entry("within max x", 10, "max x", exr.Box2i{XMin: 1, YMin: 2, XMax: 333, YMax: 444}),
			Entry("within max y", 15, "max y", exr.Box2i{XMin: 1, YMin: 2, XMax: 3, YMax: 444}),
		)
	})

	Describe("Width and Height", func() {
		DescribeTable("count the columns and rows, maximums included",
			func(box exr.Box2i, expectedWidth, expectedHeight int) {
				Expect(box.Width()).To(Equal(expectedWidth))
				Expect(box.Height()).To(Equal(expectedHeight))
			},
			Entry("single pixel", exr.Box2i{XMin: 0, YMin: 0, XMax: 0, YMax: 0}, 1, 1),
			Entry("full HD from the origin", exr.Box2i{XMin: 0, YMin: 0, XMax: 1919, YMax: 1079}, 1920, 1080),
			Entry("negative minimums", exr.Box2i{XMin: -10, YMin: -5, XMax: 9, YMax: 4}, 20, 10),
			Entry("entirely negative", exr.Box2i{XMin: -20, YMin: -30, XMax: -11, YMax: -1}, 10, 30),
			Entry("empty, maximum one below minimum", exr.Box2i{XMin: 5, YMin: 5, XMax: 4, YMax: 4}, 0, 0),
			Entry("inverted", exr.Box2i{XMin: 100, YMin: 50, XMax: 0, YMax: 0}, 0, 0),
			Entry("empty width only", exr.Box2i{XMin: 1, YMin: 0, XMax: 0, YMax: 9}, 0, 10),
		)

		It("does not overflow for the widest possible box", func() {
			if math.MaxInt == math.MaxInt32 {
				Skip("int is 32 bits on this platform")
			}
			box := exr.Box2i{XMin: math.MinInt32, YMin: math.MinInt32, XMax: math.MaxInt32, YMax: math.MaxInt32}
			Expect(box.Width()).To(Equal(1 << 32))
			Expect(box.Height()).To(Equal(1 << 32))
		})
	})

	Describe("Contains", func() {
		outer := exr.Box2i{XMin: 0, YMin: 0, XMax: 99, YMax: 49}

		DescribeTable("reports whether the other box lies within, edges included",
			func(other exr.Box2i, expected bool) {
				Expect(outer.Contains(other)).To(Equal(expected))
			},
			Entry("itself", outer, true),
			Entry("strictly inside", exr.Box2i{XMin: 10, YMin: 10, XMax: 20, YMax: 20}, true),
			Entry("touching every edge from inside", exr.Box2i{XMin: 0, YMin: 0, XMax: 99, YMax: 49}, true),
			Entry("single corner pixel", exr.Box2i{XMin: 99, YMin: 49, XMax: 99, YMax: 49}, true),
			Entry("past the left edge", exr.Box2i{XMin: -1, YMin: 0, XMax: 99, YMax: 49}, false),
			Entry("past the top edge", exr.Box2i{XMin: 0, YMin: -1, XMax: 99, YMax: 49}, false),
			Entry("past the right edge", exr.Box2i{XMin: 0, YMin: 0, XMax: 100, YMax: 49}, false),
			Entry("past the bottom edge", exr.Box2i{XMin: 0, YMin: 0, XMax: 99, YMax: 50}, false),
			Entry("larger on every side", exr.Box2i{XMin: -1, YMin: -1, XMax: 100, YMax: 50}, false),
			Entry("disjoint", exr.Box2i{XMin: 200, YMin: 200, XMax: 300, YMax: 300}, false),
		)

		It("is not symmetric", func() {
			inner := exr.Box2i{XMin: 10, YMin: 10, XMax: 20, YMax: 20}
			Expect(outer.Contains(inner)).To(BeTrue())
			Expect(inner.Contains(outer)).To(BeFalse())
		})
	})
})
