# Gemini Video Generator

This is a CLI tool written in Go that automatically generates short videos based on a given topic using Google's Gemini API and FFmpeg.

## Features

- **AI Script Generation**: Uses Google's Gemini 1.5 Flash model to generate a 3-scene script for your topic.
- **Automated Video Creation**: Generates simple video slides with text overlays.
- **FFmpeg Integration**: Stitches the generated frames into a finalized `.mp4` video.

## Prerequisites

Before running this project, ensure you have the following installed:

1.  **Go** (1.21 or later)
2.  **FFmpeg** (Must be in your system PATH)
3.  **Gemini API Key**: You can get one from [Google AI Studio](https://aistudio.google.com/).
4.  **Fonts**: The code currently looks for `/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf`. Make sure this exists or update the path in `main.go`.

## Installation

1.  Clone the repository or navigate to the project directory.
2.  Install dependencies:
    ```bash
    go mod tidy
    ```

## Usage

You can run the tool directly using `go run`:

```bash
go run main.go -topic "Your Topic Here" -api-key "YOUR_GEMINI_API_KEY"
```

### Flags

-   `-topic`: (Required) The topic you want the video to be about.
-   `-api-key`: (Optional) Your Gemini API Key. Alternatively, you can set the `GEMINI_API_KEY` environment variable.
-   `-output`: (Optional) The output filename. Defaults to `output.mp4`.

### Example

Using an environment variable for the API key:

```bash
export GEMINI_API_KEY="your_actual_api_key"
go run main.go -topic "Evolution of AI" -output "ai_evolution.mp4"
```

## How It Works

1.  **Input**: Takes a topic and API key.
2.  **Script Generation**: Sends a prompt to Gemini 1.5 Flash to create 3 short text scenes related to the topic.
3.  **Image Generation**: Uses the `gg` library to draw 1280x720 frames with a blue background and the generated text centered on the screen.
4.  **Video Rendering**: Commands `ffmpeg` to combine these images into a video file, displaying each scene for 3 seconds.
