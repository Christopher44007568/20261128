package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

// WritePPM writes a binary P6 PPM. The comment records which variant and
// which state contract the image represents.
func WritePPM(path, comment string, frame *Framebuffer) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	header := fmt.Sprintf("P6\n# %s\n%d %d\n255\n", comment, frame.Width, frame.Height)
	if _, err := writer.WriteString(header); err != nil {
		return err
	}

	buffer := make([]byte, 0, frame.Width*3)
	for y := 0; y < frame.Height; y++ {
		buffer = buffer[:0]
		for x := 0; x < frame.Width; x++ {
			c := quantize(frame.Color[frame.index(x, y)])
			buffer = append(buffer, channelByte(c.R), channelByte(c.G), channelByte(c.B))
		}
		if _, err := writer.Write(buffer); err != nil {
			return err
		}
	}
	return writer.Flush()
}
