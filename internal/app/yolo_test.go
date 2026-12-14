package app

import (
	"context"
	"image"
	"os"
	"strings"
	"testing"

	ort "github.com/yalue/onnxruntime_go"
	"gocv.io/x/gocv"
)

func TestPersonConfidence(t *testing.T) {
	channelsFirst := make([]float32, 84*3)
	channelsFirst[4*3+1] = 0.87
	confidence, err := personConfidence(channelsFirst, ort.NewShape(1, 84, 3))
	if err != nil || confidence != 0.87 {
		t.Fatalf("channels-first confidence = %v, error = %v", confidence, err)
	}

	detectionsFirst := make([]float32, 3*84)
	detectionsFirst[2*84+4] = 0.76
	confidence, err = personConfidence(detectionsFirst, ort.NewShape(1, 3, 84))
	if err != nil || confidence != 0.76 {
		t.Fatalf("detections-first confidence = %v, error = %v", confidence, err)
	}

	if _, err := personConfidence(make([]float32, 4), ort.NewShape(2, 2)); err == nil {
		t.Fatal("accepted unsupported YOLO output")
	}
}

func TestLetterboxFor(t *testing.T) {
	for _, test := range []struct {
		width, height int
		want          letterbox
	}{
		{1920, 1080, letterbox{width: 640, height: 360, left: 0, top: 140}},
		{1080, 1920, letterbox{width: 360, height: 640, left: 140, top: 0}},
		{640, 640, letterbox{width: 640, height: 640}},
		{320, 180, letterbox{width: 640, height: 360, left: 0, top: 140}},
		{1280, 721, letterbox{width: 640, height: 361, left: 0, top: 139}},
		{10000, 1, letterbox{width: 640, height: 1, left: 0, top: 319}},
	} {
		if got := letterboxFor(test.width, test.height); got != test.want {
			t.Errorf("letterboxFor(%d, %d) = %+v, want %+v", test.width, test.height, got, test.want)
		}
	}
}

func TestYOLOInputLetterboxesFrames(t *testing.T) {
	// A 16:9 frame, blue (BGR) on the left half and red on the right half.
	frame := gocv.NewMatWithSizeFromScalar(gocv.NewScalar(255, 0, 0, 0), 720, 1280, gocv.MatTypeCV8UC3)
	defer frame.Close()
	right := frame.Region(image.Rect(640, 0, 1280, 720))
	right.SetTo(gocv.NewScalar(0, 0, 255, 0))
	right.Close()

	input, err := yoloInput(frame)
	if err != nil {
		t.Fatal(err)
	}
	plane := yoloInputSize * yoloInputSize
	if len(input) != 3*plane {
		t.Fatalf("input has %d values, want %d", len(input), 3*plane)
	}
	rgb := func(x, y int) [3]float32 {
		pixel := y*yoloInputSize + x
		return [3]float32{input[pixel], input[plane+pixel], input[2*plane+pixel]}
	}
	grey := float32(114) / 255
	for _, check := range []struct {
		name string
		x, y int
		want [3]float32
	}{
		{"top padding", 320, 0, [3]float32{grey, grey, grey}},
		{"last padding row above", 320, 139, [3]float32{grey, grey, grey}},
		{"first frame row", 100, 140, [3]float32{0, 0, 1}},
		{"left half", 100, 320, [3]float32{0, 0, 1}},
		{"right half", 540, 320, [3]float32{1, 0, 0}},
		{"last frame row", 540, 499, [3]float32{1, 0, 0}},
		{"bottom padding", 320, 639, [3]float32{grey, grey, grey}},
	} {
		if got := rgb(check.x, check.y); got != check.want {
			t.Errorf("%s (%d, %d) = %v, want %v", check.name, check.x, check.y, got, check.want)
		}
	}

	if _, err := yoloInput(gocv.NewMat()); err == nil {
		t.Fatal("accepted an empty frame")
	}
}

func TestYOLOConfiguration(t *testing.T) {
	directory := t.TempDir()
	modelPath := directory + "/yolo.onnx"
	runtimePath := directory + "/onnxruntime.so"
	for _, path := range []string{modelPath, runtimePath} {
		if err := os.WriteFile(path, []byte("runtime"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("YOLO_MODEL", modelPath)
	t.Setenv("ONNXRUNTIME_SHARED_LIBRARY", runtimePath)
	detector, err := newYOLOPersonDetector()
	if err != nil {
		t.Fatal(err)
	}
	if detector.modelPath != modelPath || detector.runtimePath != runtimePath || detector.confidence != 0.5 || detector.sampleFPS != 1 {
		t.Fatalf("unexpected detector configuration: %+v", detector)
	}

	for name, value := range map[string]string{
		"YOLO_CONFIDENCE":            "1.1",
		"YOLO_SAMPLE_FPS":            "0",
		"YOLO_MODEL":                 modelPath + "-missing",
		"ONNXRUNTIME_SHARED_LIBRARY": runtimePath + "-missing",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("YOLO_MODEL", modelPath)
			t.Setenv("ONNXRUNTIME_SHARED_LIBRARY", runtimePath)
			t.Setenv(name, value)
			if _, err := newYOLOPersonDetector(); err == nil || strings.TrimSpace(err.Error()) == "" {
				t.Fatalf("accepted %s=%q", name, value)
			}
		})
	}
}

func TestYOLOModelIntegration(t *testing.T) {
	modelPath := os.Getenv("YOLO_MODEL_INTEGRATION")
	runtimePath := os.Getenv("ONNXRUNTIME_SHARED_LIBRARY_INTEGRATION")
	if modelPath == "" || runtimePath == "" {
		t.Skip("set YOLO_MODEL_INTEGRATION and ONNXRUNTIME_SHARED_LIBRARY_INTEGRATION to exercise an ONNX model")
	}
	videoPath := t.TempDir() + "/blank.avi"
	writer, err := gocv.VideoWriterFile(videoPath, "MJPG", 10, yoloInputSize, yoloInputSize, true)
	if err != nil {
		t.Fatal(err)
	}
	frame := gocv.NewMatWithSize(yoloInputSize, yoloInputSize, gocv.MatTypeCV8UC3)
	for range 30 {
		if err := writer.Write(frame); err != nil {
			t.Fatal(err)
		}
	}
	frame.Close()
	writer.Close()
	media, err := os.ReadFile(videoPath)
	if err != nil {
		t.Fatal(err)
	}
	detector := yoloPersonDetector{
		modelPath:   modelPath,
		runtimePath: runtimePath,
		confidence:  0.5,
		sampleFPS:   1,
	}
	detection, err := detector.Detect(context.Background(), media)
	if err != nil {
		t.Fatal(err)
	}
	defer ort.DestroyEnvironment()
	if detection.Detected || detection.FramesAnalyzed != 3 {
		t.Fatalf("unexpected blank-video detection: %+v", detection)
	}
}
