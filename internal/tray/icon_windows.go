//go:build windows

package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

var (
	colorGreen = color.RGBA{0x2e, 0xa0, 0x43, 0xff}
	colorRed   = color.RGBA{0xd9, 0x3a, 0x2f, 0xff}
	colorGray  = color.RGBA{0x8a, 0x8a, 0x8a, 0xff}
)

const iconSize = 32

var iconCache = map[color.RGBA][]byte{}

// dotIcon renders a solid-color circle and returns it encoded as ICO bytes,
// generated on the fly so the binary doesn't need a bundled asset file.
func dotIcon(c color.RGBA) []byte {
	if cached, ok := iconCache[c]; ok {
		return cached
	}

	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))
	cx, cy, r := float64(iconSize)/2, float64(iconSize)/2, float64(iconSize)/2-2
	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if dx*dx+dy*dy <= r*r {
				img.Set(x, y, c)
			}
		}
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, img)
	ico := encodeICO(pngBuf.Bytes(), iconSize)
	iconCache[c] = ico
	return ico
}

// encodeICO wraps a single PNG image in a minimal ICO container, the
// PNG-in-ICO format Windows Vista+ accepts directly without BMP re-encoding.
func encodeICO(pngData []byte, size int) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // type: icon
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // image count

	buf.WriteByte(byte(size)) // width
	buf.WriteByte(byte(size)) // height
	buf.WriteByte(0)          // color palette size (n/a for PNG)
	buf.WriteByte(0)          // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))              // color planes
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))             // bits per pixel
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(pngData)))   // image data size
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16))           // offset: header + one dir entry
	buf.Write(pngData)
	return buf.Bytes()
}
