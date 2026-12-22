package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

func DecodeJSON[T any](
	w http.ResponseWriter,
	r *http.Request,
	maxBodyBytes int64,
) (*T, bool) {
	mediaType, _, err := mime.ParseMediaType(
		r.Header.Get("Content-Type"),
	)

	if err != nil || mediaType != "application/json" {
		WriteError(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"Content-Type must be application/json.",
		)

		return nil, false
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	body, err := io.ReadAll(r.Body)

	var sizeErr *http.MaxBytesError

	if errors.As(err, &sizeErr) {
		WriteError(
			w,
			http.StatusRequestEntityTooLarge,
			"request_too_large",
			"The request body exceeds the permitted size.",
		)

		return nil, false
	}

	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"Invalid request.",
		)

		return nil, false
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	var request *T

	err = decoder.Decode(&request)

	if err != nil || request == nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"The request body contains invalid JSON or unexpected fields.",
		)

		return nil, false
	}

	var extra any

	err = decoder.Decode(&extra)

	if !errors.Is(err, io.EOF) {
		WriteError(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"The request body must contain exactly one JSON object.",
		)

		return nil, false
	}

	return request, true
}
