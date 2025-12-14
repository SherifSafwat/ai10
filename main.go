package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, World!")

	// Uncomment the following lines to test voice recording
	// fmt.Println("Recording 5 seconds of audio to command.wav...")
	// if err := voice.RecordCommand(5*time.Second, "command.wav"); err != nil {
	// 	log.Fatalf("Error recording: %v", err)
	// }
	// fmt.Println("Done. Saved to command.wav")
}
