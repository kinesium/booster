package voice

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// rate is how many samples a second the voice has, each of 16 bits, on one channel.
const rate = 24000

var errSound = errors.New("the sound is no WAV of 24 kHz, 16 bits and one channel")

func samplesOf(wav []byte) ([]int16, error) {
	if len(wav) < 12 || string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		return nil, errSound
	}
	known := false
	for rest := wav[12:]; len(rest) >= 8; {
		id, size := string(rest[:4]), int(binary.LittleEndian.Uint32(rest[4:8]))
		body := rest[8:]
		if size > len(body) {
			size = len(body)
		}
		switch id {
		case "fmt ":
			known = size >= 16 && binary.LittleEndian.Uint16(body[2:]) == 1 && binary.LittleEndian.Uint32(body[4:]) == rate && binary.LittleEndian.Uint16(body[14:]) == 16
		case "data":
			if !known {
				return nil, errSound
			}
			samples := make([]int16, size/2)
			for i := range samples {
				samples[i] = int16(binary.LittleEndian.Uint16(body[2*i:]))
			}
			return samples, nil
		}
		rest = body[min(size+size%2, len(body)):]
	}
	return nil, errSound
}

func wavOf(samples []int16) []byte {
	var b bytes.Buffer
	size := uint32(2 * len(samples))
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, 36+size)
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, struct {
		Size           uint32
		Form, Channels uint16
		Rate, Bytes    uint32
		Block, Bits    uint16
	}{16, 1, 1, rate, rate * 2, 2, 16})
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, size)
	_ = binary.Write(&b, binary.LittleEndian, samples)
	return b.Bytes()
}
