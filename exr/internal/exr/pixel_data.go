package exr

import (
	"fmt"
	"io"

	"github.com/x448/float16"
)

type PixelData interface {
	LineSize() int
	ReadLine(in io.Reader, y int) error
	Float32(x, y int) float32
}

func NewNopPixelData(value float32) PixelData {
	return &nopPixelData{
		value: value,
	}
}

type nopPixelData struct {
	value float32
}

func (d *nopPixelData) LineSize() int {
	return 0
}

func (d *nopPixelData) ReadLine(in io.Reader, y int) error {
	return fmt.Errorf("cannot read into nop pixel data")
}

func (d *nopPixelData) Float32(x, y int) float32 {
	return d.value
}

func NewUint32PixelData(window Box2i, xSampling, ySampling int32) PixelData {
	return &uint32PixelData{
		width: int32(window.Width()) / xSampling,
	}
}

type uint32PixelData struct {
	width int32
}

func (d *uint32PixelData) LineSize() int {
	return int(d.width) * 4
}

func (d *uint32PixelData) ReadLine(in io.Reader, y int) error {
	if _, err := io.CopyN(io.Discard, in, int64(d.width)*4); err != nil {
		return fmt.Errorf("reading uint32 pixel slice: %w", err)
	}
	return nil
}

func (d *uint32PixelData) Float32(x, y int) float32 {
	return 0.0 // uint32 is used for object reference, not colors
}

func NewFloat16PixelData(window Box2i, xSampling, ySampling int32) PixelData {
	width := int32(window.Width()) / xSampling
	height := int32(window.Height()) / ySampling
	return &float16PixelData{
		window:    window,
		xSampling: xSampling,
		ySampling: ySampling,
		pixels:    make([]float16.Float16, width*height),
	}
}

type float16PixelData struct {
	window    Box2i
	xSampling int32
	ySampling int32
	pixels    []float16.Float16
}

func (d *float16PixelData) LineSize() int {
	width := int32(d.window.Width()) / d.xSampling
	return int(width) * 2
}

func (d *float16PixelData) ReadLine(in io.Reader, y int) error {
	width := int32(d.window.Width()) / d.xSampling
	newY := (int32(y) - d.window.YMin) / d.ySampling
	offset := newY * width
	if err := Read(in, d.pixels[offset:offset+width:offset+width]); err != nil {
		return fmt.Errorf("reading float16 pixel slice: %w", err)
	}
	return nil
}

func (d *float16PixelData) Float32(x, y int) float32 {
	offX := (int32(x) - d.window.XMin) / d.xSampling
	offY := (int32(y) - d.window.YMin) / d.ySampling
	width := int32(d.window.Width()) / d.xSampling

	value := d.pixels[offX+width*offY]
	if value.IsInf(0) {
		value = float16.Frombits(uint16(0x7bff)) // max value
	}
	if value.IsNaN() {
		value = float16.Frombits(uint16(0x0000)) // min value
	}
	return value.Float32()
}

func NewFloat32PixelData(window Box2i, xSampling, ySampling int32) PixelData {
	width := int32(window.Width()) / xSampling
	height := int32(window.Height()) / ySampling
	return &float32PixelData{
		window:    window,
		xSampling: xSampling,
		ySampling: ySampling,
		pixels:    make([]float32, width*height),
	}
}

type float32PixelData struct {
	window    Box2i
	xSampling int32
	ySampling int32
	pixels    []float32
}

func (d *float32PixelData) LineSize() int {
	width := int32(d.window.Width()) / d.xSampling
	return int(width) * 4
}

func (d *float32PixelData) ReadLine(in io.Reader, y int) error {
	width := int32(d.window.Width()) / d.xSampling
	newY := (int32(y) - d.window.YMin) / d.ySampling
	offset := newY * width
	if err := Read(in, d.pixels[offset:offset+width:offset+width]); err != nil {
		return fmt.Errorf("reading float32 pixel slice: %w", err)
	}
	return nil
}

func (d *float32PixelData) Float32(x, y int) float32 {
	offX := (int32(x) - d.window.XMin) / d.xSampling
	offY := (int32(y) - d.window.YMin) / d.ySampling
	width := int32(d.window.Width()) / d.xSampling
	return d.pixels[offX+width*offY]
}
