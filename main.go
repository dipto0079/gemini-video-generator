package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"gemini-video-gen/internal/gemini"
	"gemini-video-gen/internal/video"
)

func main() {
	apiKey := flag.String("api-key", "", "Gemini API Key")
	topic := flag.String("topic", "", "Topic for the video")
	output := flag.String("output", "output.mp4", "Output video file")
	flag.Parse()

	if *apiKey == "" {
		// Try getting from env
		*apiKey = os.Getenv("GEMINI_API_KEY")
	}

	if *apiKey == "" {
		log.Fatal("API key is required. Use -api-key flag or GEMINI_API_KEY env var.")
	}

	if *topic == "" {
		log.Fatal("Topic is required. Use -topic flag.")
	}

	ctx := context.Background()

	fmt.Printf("Generating script for topic: %s...\n", *topic)
	scenes, err := gemini.GenerateScript(ctx, *apiKey, *topic)
	if err != nil {
		log.Fatalf("Error generating script: %v", err)
	}

	fmt.Printf("Generated %d scenes.\n", len(scenes))
	for i, s := range scenes {
		fmt.Printf("Scene %d: %s\n", i+1, s.Text)
	}

	// Create a temporary directory for frames
	tempDir, err := os.MkdirTemp("", "gemini-video-frames")
	if err != nil {
		log.Fatalf("Error creating temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir) // Clean up

	fontPath := "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
	// Fallback check or allow flag? For now hardcode as we found it.

	fmt.Println("Generating frames...")
	if err := video.GenerateFrames(scenes, tempDir, fontPath); err != nil {
		log.Fatalf("Error generating frames: %v", err)
	}

	fmt.Printf("Rendering video to %s...\n", *output)
	if err := video.RenderVideo(tempDir, *output); err != nil {
		log.Fatalf("Error rendering video: %v", err)
	}

	fmt.Println("Done!")
}
