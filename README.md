# Facialytics

Facialytics is a Go HTTP API for detecting and analyzing faces in uploaded images. It uses OpenCV through GoCV, with the YuNet model for face detection and the SFace model to produce a feature embedding for each detected face.

For each face, the API returns its bounding box, eye and facial landmarks, detection confidence score, and face embedding. The embedding can be used by a client as input to its own face-matching workflow; Facialytics does not store images or perform identity matching.

## Features

- Accepts JPEG and PNG images as multipart form uploads.
- Detects faces and returns facial landmarks and confidence scores.
- Produces a face-recognition embedding for each detection.
- Protects the API with an `X-API-Key` header.
- Uses configurable ONNX models and OpenCV detection parameters.

## API

### `POST /analyze-image`

Send an image as the `image` field in a `multipart/form-data` request and provide the configured API key in the `X-API-Key` header.

```sh
curl -X POST http://localhost:8080/analyze-image \
  -H "X-API-Key: change-me" \
  -F "image=@/path/to/image.jpg"
```

On success, the endpoint responds with a JSON array of face detections. Each item contains:

| Field | Description |
| --- | --- |
| `boundingBox` | Face bounding box coordinates in pixels, as defined in the OpenAPI schema. |
| `rightEye`, `leftEye` | Eye center coordinates `[x, y]`. |
| `nose` | Nose-tip coordinates `[x, y]`. |
| `rightMouthCorner`, `leftMouthCorner` | Mouth-corner coordinates `[x, y]`. |
| `score` | Face-detection confidence score from 0 to 1. |
| `embedding` | Face feature vector for downstream matching workflows. |

The endpoint returns `400` for a missing or invalid upload, `401` when the API key is missing or invalid, and `500` if image processing fails. See [`api/openapi.yaml`](api/openapi.yaml) for the complete request and response schema.

## Run with Docker

The project includes scripts to build and run the Docker image:

```sh
bash scripts/docker-build.sh
bash scripts/docker-run.sh
```

[`scripts/docker-build.sh`](scripts/docker-build.sh) builds the image as `facialytics:latest`. [`scripts/docker-run.sh`](scripts/docker-run.sh) starts it on port `8081` and currently sets the example API key to `12345`; change that value before using the script beyond local testing. The script runs the container in detached mode.

## Configuration

Configure the service with environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `FACIALYTICS_PORT` | `8080` | HTTP server port. |
| `FACIALYTICS_API_KEY` | Empty | Expected value of the `X-API-Key` header. Set this before starting the service. |
| `FACIALYTICS_DETECTOR_MODEL_PATH` | Empty | Path to the YuNet ONNX face-detection model. |
| `FACIALYTICS_RECOGNIZER_MODEL_PATH` | Empty | Path to the SFace ONNX face-recognition model. |
| `FACIALYTICS_SCORE_THRESHOLD` | `0.9` | Minimum face-detection confidence threshold. |
| `FACIALYTICS_NMS_THRESHOLD` | `0.3` | Non-maximum suppression threshold. |
| `FACIALYTICS_MAX_DETECTED_FACES` | `5000` | Maximum number of detections considered by the detector. |
| `FACIALYTICS_OPENCV_BACKEND_ID` | `0` | OpenCV DNN backend identifier. |
| `FACIALYTICS_OPENCV_TARGET_ID` | `0` | OpenCV DNN target identifier. |

The Docker image sets both model paths to the models copied into the image. When running outside Docker, provide valid paths to both ONNX model files.

## Development

The project uses Go 1.26.10, Gin, and GoCV 0.43.0. Building or running outside Docker also requires a compatible OpenCV installation for GoCV and both ONNX model files.

```sh
go test ./...
go run ./cmd
```

Set the API key and model paths in the environment before running the server locally. The API contract is maintained in `api/openapi.yaml`; regenerate the Gin server, types, and embedded specification with `scripts/oapi-codegen-generate.sh` after changing the contract.

## Project layout

```text
api/                   OpenAPI contract
cmd/                   Application entry point
internal/api/          HTTP handlers and API-key middleware
internal/config/       Environment-variable helpers
internal/core/         Image decoding, face detection, and embedding extraction
internal/generated/    Generated OpenAPI types and Gin server
models/                YuNet and SFace ONNX models
scripts/               Docker and OpenAPI generation scripts
```
