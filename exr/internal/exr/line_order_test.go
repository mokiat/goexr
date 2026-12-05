package exr_test

import (
	"bytes"
	"io"

	"github.com/mokiat/gblob"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr/internal/exr"
)

var _ = Describe("LineOrder", func() {

	Describe("ReadFrom", func() {
		var (
			in        *bytes.Reader
			lineOrder exr.LineOrder
			err       error
		)

		JustBeforeEach(func() {
			lineOrder = exr.LineOrder(0xAA)
			err = lineOrder.ReadFrom(gblob.NewLittleEndianReader(in))
		})

		When("the input holds a known line order followed by more data", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x01, 0x63, 0x68})
			})

			It("succeeds", func() {
				Expect(err).ToNot(HaveOccurred())
			})

			It("reads the line order", func() {
				Expect(lineOrder).To(Equal(exr.LineOrderDecreasingY))
			})

			It("consumes only one byte", func() {
				rest, readErr := io.ReadAll(in)
				Expect(readErr).ToNot(HaveOccurred())
				Expect(rest).To(Equal([]byte{0x63, 0x68}))
			})
		})

		When("the input holds an unknown line order", func() {
			BeforeEach(func() {
				in = bytes.NewReader([]byte{0x07})
			})

			It("reads it without validating", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(lineOrder).To(Equal(exr.LineOrder(7)))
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
				Expect(lineOrder).To(Equal(exr.LineOrder(0xAA)))
			})
		})
	})

	Describe("String", func() {
		DescribeTable("returns the name from the EXR specification",
			func(lineOrder exr.LineOrder, expected string) {
				Expect(lineOrder.String()).To(Equal(expected))
			},
			Entry("increasing y", exr.LineOrderIncreasingY, "INCREASING_Y"),
			Entry("decreasing y", exr.LineOrderDecreasingY, "DECREASING_Y"),
			Entry("random y", exr.LineOrderRandomY, "RANDOM_Y"),
			Entry("first unknown value", exr.LineOrder(3), "UNKNOWN(3)"),
			Entry("highest unknown value", exr.LineOrder(255), "UNKNOWN(255)"),
		)
	})
})
