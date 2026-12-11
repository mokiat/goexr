package exr_test

import (
	"image"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/goexr/exr"
)

var _ = Describe("Decode", func() {
	var img *exr.RGBAImage

	decodeTestImage := func(name string) *exr.RGBAImage {
		GinkgoHelper()
		file, err := os.Open(filepath.Join("testdata", name))
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(file.Close)

		img, err := exr.Decode(file)
		Expect(err).ToNot(HaveOccurred())
		Expect(img).To(BeAssignableToTypeOf(&exr.RGBAImage{}))
		return img.(*exr.RGBAImage)
	}

	Describe("an image whose display window equals its data window", func() {
		BeforeEach(func() {
			img = decodeTestImage("rgba.exr")
		})

		It("has the RGBA color model", func() {
			Expect(img.ColorModel()).To(BeIdenticalTo(exr.RGBAModel))
		})

		It("has bounds equal to the display window", func() {
			Expect(img.Bounds()).To(Equal(image.Rect(0, 0, 3, 2)))
		})

		It("returns the upper-left pixel at Bounds().Min", func() {
			Expect(img.At(0, 0)).To(Equal(exr.RGBAColor{R: 1.0, G: 2.0, B: 3.0, A: 0.10}))
		})

		It("returns the lower-right pixel at Bounds().Max - 1", func() {
			Expect(img.At(2, 1)).To(Equal(exr.RGBAColor{R: 1.5, G: 3.25, B: 3.5, A: 0.60}))
		})

		It("maps x to columns and y to rows", func() {
			Expect(img.At(2, 0)).To(Equal(exr.RGBAColor{R: 1.2, G: 2.5, B: 3.2, A: 0.30}))
			Expect(img.At(0, 1)).To(Equal(exr.RGBAColor{R: 1.3, G: 2.75, B: 3.3, A: 0.40}))
		})

		DescribeTable("returns a zero color outside of the bounds",
			func(x, y int) {
				Expect(img.At(x, y)).To(Equal(exr.RGBAColor{}))
			},
			Entry("left", -1, 0),
			Entry("top", 0, -1),
			Entry("right", 3, 0),
			Entry("bottom", 0, 2),
			Entry("far away", 1000, -1000),
		)
	})

	Describe("an image with a display window offset from the origin", func() {
		BeforeEach(func() {
			img = decodeTestImage("offset.exr")
		})

		It("has bounds that do not contain the origin", func() {
			Expect(img.Bounds()).To(Equal(image.Rect(10, 20, 12, 22)))
		})

		It("addresses pixels in absolute coordinates", func() {
			Expect(img.At(10, 20).(exr.RGBAColor).R).To(Equal(float32(1)))
			Expect(img.At(11, 20).(exr.RGBAColor).R).To(Equal(float32(2)))
			Expect(img.At(10, 21).(exr.RGBAColor).R).To(Equal(float32(3)))
			Expect(img.At(11, 21).(exr.RGBAColor).R).To(Equal(float32(4)))
		})

		It("returns a zero color at the origin", func() {
			Expect(img.At(0, 0)).To(Equal(exr.RGBAColor{}))
		})
	})

	Describe("an image with a display window inside its data window", func() {
		BeforeEach(func() {
			img = decodeTestImage("cropped.exr")
		})

		It("has bounds equal to the display window", func() {
			Expect(img.Bounds()).To(Equal(image.Rect(1, 1, 3, 2)))
		})

		It("returns the data window pixels at the same coordinates", func() {
			Expect(img.At(1, 1).(exr.RGBAColor).R).To(Equal(float32(5)))
			Expect(img.At(2, 1).(exr.RGBAColor).R).To(Equal(float32(6)))
		})

		It("hides data window pixels outside of the display window", func() {
			Expect(img.At(0, 0)).To(Equal(exr.RGBAColor{}))
			Expect(img.At(3, 2)).To(Equal(exr.RGBAColor{}))
		})
	})

	Describe("an image with missing channels", func() {
		BeforeEach(func() {
			img = decodeTestImage("green_only.exr")
		})

		It("uses zero for missing color channels and one for missing alpha", func() {
			Expect(img.At(0, 0)).To(Equal(exr.RGBAColor{R: 0, G: 0.5, B: 0, A: 1}))
		})
	})

	Describe("an image with channels other than R, G, B, and A", func() {
		BeforeEach(func() {
			img = decodeTestImage("extra_channels.exr")
		})

		It("ignores the extra channels", func() {
			Expect(img.At(0, 0)).To(Equal(exr.RGBAColor{R: 0.25, A: 1}))
			Expect(img.At(1, 0)).To(Equal(exr.RGBAColor{R: 0.75, A: 1}))
		})
	})

	Describe("an image with a uint channel named R", func() {
		BeforeEach(func() {
			img = decodeTestImage("uint_red.exr")
		})

		It("reports zero, since uint channels do not hold colors", func() {
			Expect(img.At(0, 0)).To(Equal(exr.RGBAColor{R: 0, A: 1}))
		})
	})

	Describe("an image with non-finite half values", func() {
		BeforeEach(func() {
			img = decodeTestImage("half_non_finite.exr")
		})

		It("clamps positive infinity to the largest half value", func() {
			Expect(img.At(0, 0).(exr.RGBAColor).R).To(Equal(float32(65504)))
		})

		It("clamps negative infinity to the largest half value", func() {
			Expect(img.At(1, 0).(exr.RGBAColor).R).To(Equal(float32(65504)))
		})

		It("replaces NaN with zero", func() {
			Expect(img.At(2, 0).(exr.RGBAColor).R).To(Equal(float32(0)))
		})
	})
})
