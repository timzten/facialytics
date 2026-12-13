# Project Description

Facialytics is a Go HTTP API that accepts image uploads and returns detected faces, facial landmarks, confidence scores, and face-recognition embeddings. It uses OpenCV through GoCV for face detection and feature extraction. The API contract is defined in `api/openapi.yaml`, with generated Gin server and model code in `internal/generated`.

# Tech Stack

- Go 1.26.10
- Gin for HTTP routing and middleware
- GoCV 0.43.0 with OpenCV 4.13.0 for image processing
- OpenAPI 3.0.3 and `oapi-codegen` for API types, Gin handlers, and embedded specification
- ONNX YuNet face-detection and SFace face-recognition models in `models/`
- Docker multi-stage build and runtime images based on `gocv/opencv:4.13.0`

# Conventions

- Keep application code under `internal/`, with HTTP concerns in `internal/api`, image analysis in `internal/core`, configuration helpers in `internal/config`, and generated API code in `internal/generated`.
- Treat `api/openapi.yaml` as the source of truth for the API contract. Regenerate `internal/generated/server.gen.go` with `scripts/oapi-codegen-generate.sh`; do not hand-edit generated code.
- Follow standard Go formatting (`gofmt`), use standard error wrapping with `%w`, and release GoCV resources such as `gocv.Mat` when finished.
- Read configuration from environment variables using the existing helpers in `internal/config`. Keep model paths and analysis settings configurable with the existing `FACIALYTICS_*` variables.
- Preserve the API's existing behavior: image analysis is a multipart `POST /analyze-image` request, authenticated with the `X-API-Key` header, and responses follow the OpenAPI schema.
- Keep code and documentation in English.

# Workflow

- Always use **Conventional Commits** when working with Git. Use one of these types: `feat`, `fix`, `docs`, `chore`, `refactor`, `test`, or `style`.
- Write commit messages in **English**.
- **Never push without explicit confirmation.** Ask for confirmation before every `git push`; prior approval does not authorize later pushes.