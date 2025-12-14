package voice

import (
	"fmt"
	"os"
	"time"

	"github.com/gen2brain/malgo"
	"github.com/go-audio/audio"
	"github.com/go-audio/wav"
)

// RecordCommand records audio from the default microphone for a specified duration
// and saves it to a WAV file.
func RecordCommand(duration time.Duration, filename string) error {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return fmt.Errorf("failed to init context: %w", err)
	}
	defer func() {
		_ = ctx.Uninit()
		ctx.Free()
	}()

	deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
	deviceConfig.Capture.Format = malgo.FormatS16
	deviceConfig.Capture.Channels = 1
	deviceConfig.SampleRate = 44100
	deviceConfig.Alsa.NoMMap = 1

	// Buffer to store recorded data
	var recordedData []int

	// Callback function to capture audio
	onRecvFrames := func(pOutputSample, pInputSamples []byte, framecount uint32) {
		// Convert input samples to int16 and append to buffer
		// Each sample is 2 bytes (FormatS16)
		sampleCount := int(framecount)

		// We need to manually parse the bytes since malgo returns raw bytes
		// Assuming Little Endian for most systems
		for i := 0; i < sampleCount*2; i += 2 {
			sample := int16(pInputSamples[i]) | int16(pInputSamples[i+1])<<8
			recordedData = append(recordedData, int(sample))
		}
	}

	deviceCallbacks := malgo.DeviceCallbacks{
		Data: onRecvFrames,
	}

	device, err := malgo.InitDevice(ctx.Context, deviceConfig, deviceCallbacks)
	if err != nil {
		return fmt.Errorf("failed to init device: %w", err)
	}
	defer device.Uninit()

	if err := device.Start(); err != nil {
		return fmt.Errorf("failed to start device: %w", err)
	}

	fmt.Printf("Recording for %v...\n", duration)
	time.Sleep(duration)

	if err := device.Stop(); err != nil {
		return fmt.Errorf("failed to stop device: %w", err)
	}

	// Save to WAV file
	return saveToWav(filename, recordedData, 44100)
}

func saveToWav(filename string, data []int, sampleRate int) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	// Configure WAV encoder
	e := wav.NewEncoder(f, sampleRate, 16, 1, 1)

	// Write buffer
	buf := &audio.IntBuffer{Data: data, Format: &audio.Format{SampleRate: sampleRate, NumChannels: 1}}
	if err := e.Write(buf); err != nil {
		return err
	}

	if err := e.Close(); err != nil {
		return err
	}

	return nil
}

// Transcribe is a placeholder for Convert Speech-to-Text logic
func Transcribe(filename string) (string, error) {
	// TODO: Implement STT (e.g., using OpenAI Whisper API or Google Speech API)
	return "voice command placeholder", nil
}
