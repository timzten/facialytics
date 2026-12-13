package core

import (
	"errors"
	"fmt"
	"image"
	"io"
	"mime/multipart"

	"github.com/timzten/facialytics/internal/config"
	"github.com/timzten/facialytics/internal/generated"
	"gocv.io/x/gocv"
)

var (
	detectorModelPath   = config.GetEnv("FACIALYTICS_DETECTOR_MODEL_PATH", "")
	recognizerModelPath = config.GetEnv("FACIALYTICS_RECOGNIZER_MODEL_PATH", "")
	scoreThreshold      = config.GetEnvAsFloat32("FACIALYTICS_SCORE_THRESHOLD", 0.9)
	nmsThreshold        = config.GetEnvAsFloat32("FACIALYTICS_NMS_THRESHOLD", 0.3)
	topK                = config.GetEnvAsInt("FACIALYTICS_MAX_DETECTED_FACES", 5000)
	backendId           = config.GetEnvAsInt("FACIALYTICS_OPENCV_BACKEND_ID", 0)
	targetId            = config.GetEnvAsInt("FACIALYTICS_OPENCV_TARGET_ID", 0)
)

const (
	faceColX             = 0
	faceColY             = 1
	faceColW             = 2
	faceColH             = 3
	eyeRightColX         = 4
	eyeRightColY         = 5
	eyeLeftColX          = 6
	eyeLeftColY          = 7
	noseColX             = 8
	noseColY             = 9
	mouthCornerRightColX = 10
	mouthCornerRightColY = 11
	mouthCornerLeftColX  = 12
	mouthCornerLeftColY  = 13
	faceColScore         = 14
)

type Analyzer struct{}

func NewAnalyzer() *Analyzer {
	return &Analyzer{}
}

func (a *Analyzer) Analyze(file multipart.File) (results []generated.FaceDetectionResult, retErr error) {
	img, err := decodeImage(file)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := img.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("failed to close decoded image: %w", closeErr))
		}
	}()

	detector := newFaceDetector(image.Pt(img.Cols(), img.Rows()))
	defer detector.Close()

	faces := gocv.NewMat()
	defer func() {
		if closeErr := faces.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("failed to close face detections: %w", closeErr))
		}
	}()

	detector.Detect(img, &faces)

	recognizer := newFaceRecognizer()
	defer recognizer.Close()

	return buildFaceResults(img, faces, recognizer)
}

func decodeImage(file multipart.File) (gocv.Mat, error) {
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return gocv.Mat{}, fmt.Errorf("failed to read image data: %w", err)
	}

	img, err := gocv.IMDecode(fileBytes, gocv.IMReadColor)
	if err != nil || img.Empty() {
		return gocv.Mat{}, fmt.Errorf("failed to read uploaded file payload: %w", err)
	}

	return img, nil
}

func newFaceDetector(size image.Point) gocv.FaceDetectorYN {
	return gocv.NewFaceDetectorYNWithParams(
		detectorModelPath,
		"",
		size,
		scoreThreshold,
		nmsThreshold,
		topK,
		backendId,
		targetId,
	)
}

func newFaceRecognizer() gocv.FaceRecognizerSF {
	return gocv.NewFaceRecognizerSF(
		recognizerModelPath,
		"",
	)
}

func buildFaceResults(img gocv.Mat, faces gocv.Mat, recognizer gocv.FaceRecognizerSF) ([]generated.FaceDetectionResult, error) {
	var results []generated.FaceDetectionResult

	for i := 0; i < faces.Rows(); i++ {
		embedding, err := extractEmbedding(img, faces, recognizer, i)
		if err != nil {
			return nil, err
		}

		results = append(results, generated.FaceDetectionResult{
			BoundingBox: []float32{
				faces.GetFloatAt(i, faceColX),
				faces.GetFloatAt(i, faceColY),
				faces.GetFloatAt(i, faceColW),
				faces.GetFloatAt(i, faceColH),
			},
			RightEye: []float32{
				faces.GetFloatAt(i, eyeRightColX),
				faces.GetFloatAt(i, eyeRightColY),
			},
			LeftEye: []float32{
				faces.GetFloatAt(i, eyeLeftColX),
				faces.GetFloatAt(i, eyeLeftColY),
			},
			Nose: []float32{
				faces.GetFloatAt(i, noseColX),
				faces.GetFloatAt(i, noseColY),
			},
			RightMouthCorner: []float32{
				faces.GetFloatAt(i, mouthCornerRightColX),
				faces.GetFloatAt(i, mouthCornerRightColY),
			},
			LeftMouthCorner: []float32{
				faces.GetFloatAt(i, mouthCornerLeftColX),
				faces.GetFloatAt(i, mouthCornerLeftColY),
			},
			Score:     faces.GetFloatAt(i, faceColScore),
			Embedding: embedding,
		})
	}

	return results, nil
}

func extractEmbedding(img gocv.Mat, faces gocv.Mat, recognizer gocv.FaceRecognizerSF, row int) (embedding []float32, retErr error) {
	faceRow := faces.Row(row)
	defer func() {
		if closeErr := faceRow.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("failed to close face row: %w", closeErr))
		}
	}()

	aligned := gocv.NewMat()
	defer func() {
		if closeErr := aligned.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("failed to close aligned face: %w", closeErr))
		}
	}()

	recognizer.AlignCrop(img, faceRow, &aligned)

	feature := gocv.NewMat()
	defer func() {
		if closeErr := feature.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("failed to close face feature: %w", closeErr))
		}
	}()

	recognizer.Feature(aligned, &feature)

	return matToFloatSlice(feature), nil
}

func matToFloatSlice(m gocv.Mat) []float32 {
	total := m.Total()
	out := make([]float32, total)
	for i := range total {
		out[i] = m.GetFloatAt(0, i)
	}

	return out
}
