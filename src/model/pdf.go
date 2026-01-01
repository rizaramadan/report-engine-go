package model

type GeneratePDFRequest struct {
	URL          string                 `json:"url" validate:"required"`
	Name         string                 `json:"name" validate:"required"`
	Options      map[string]interface{} `json:"options,omitempty"`
	ResponseType string                 `json:"responseType"`
	PresignedURL bool                   `json:"presignedUrl"`
}

type GeneratePDFResponse struct {
	Payload   map[string]interface{} `json:"payload"`
	Timestamp int64                  `json:"timestamp"`
}

type S3UploadResult struct {
	Location string
}
