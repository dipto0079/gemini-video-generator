package video

import (
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"

	"gemini-video-gen/internal/gemini"

	"github.com/fogleman/gg"
)

func GenerateFrames(scenes []gemini.Scene, outputDir string, fontPath string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	const width = 1280
	const height = 720

	for i, scene := range scenes {
		dc := gg.NewContext(width, height)
		
		// Background (Gradient or solid color)
		// Let's do a simple dark blue background
		dc.SetColor(color.RGBA{20, 20, 60, 255})
		dc.Clear()

		// Text
		if err := dc.LoadFontFace(fontPath, 64); err != nil {
			return fmt.Errorf("failed to load font: %w", err)
		}
		
		dc.SetColor(color.White)
		dc.DrawStringWrapped(scene.Text, float64(width)/2, float64(height)/2, 0.5, 0.5, float64(width)-200, 1.5, gg.AlignCenter)
		
		fileName := fmt.Sprintf("frame_%03d.png", i)
		filePath := filepath.Join(outputDir, fileName)
		
		if err := dc.SavePNG(filePath); err != nil {
			return fmt.Errorf("failed to save frame %d: %w", i, err)
		}
	}
	return nil
}

func RenderVideo(frameDir string, outputFile string) error {
	// ffmpeg -framerate 1/3 -i frame_%03d.png -c:v libx264 -r 30 -pix_fmt yuv420p output.mp4
	// -framerate 1/3 means each image lasts 3 seconds
	
	cmd := exec.Command("ffmpeg",
		"-y", // overwrite
		"-framerate", "1/3", 
		"-i", filepath.Join(frameDir, "frame_%03d.png"),
		"-c:v", "libx264",
		"-r", "30",
		"-pix_fmt", "yuv420p",
		outputFile,
	)
	
	// Capture output for debugging
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg failed: %s, output: %s", err, string(output))
	}
	
	return nil
}
