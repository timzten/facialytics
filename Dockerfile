FROM gocv/opencv:4.13.0 AS build

WORKDIR /build

ENV GOTOOLCHAIN=auto
ENV CGO_ENABLED=1

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o /build/bin/server ./cmd


FROM gocv/opencv:4.13.0 AS runtime

WORKDIR /app

COPY --from=build /build/bin/server ./server
COPY models ./models

ENV FACIALYTICS_DETECTOR_MODEL_PATH=/app/models/face_detection_yunet_2023mar.onnx \
    FACIALYTICS_RECOGNIZER_MODEL_PATH=/app/models/face_recognition_sface_2021dec.onnx

RUN useradd --system --no-create-home appuser

USER appuser

ENTRYPOINT ["./server"]