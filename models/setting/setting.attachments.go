package setting

const DEFAULT_ATTACHMENT_MAX_SIZE int64 = 10485760

const DEFAULT_ATTACHMENT_DAILY_UPLOAD_LIMIT int = 50

var AttachmentUploadFormatOptions = []string{
	"image/gif",
	"image/jpeg",
	"image/png",
	"image/webp",
	"application/json",
	"application/pdf",
	"application/zip",
	"application/gzip",
	"audio/mpeg",
	"audio/ogg",
	"audio/wav",
	"video/mp4",
	"video/webm",
	"text/plain",
	"text/csv",
	"text/markdown",
	"text/html",
}

var AttachmentDefaultUploadFormats = []string{
	"image/gif",
	"image/jpeg",
	"image/png",
	"image/webp",
	"application/pdf",
	"text/plain",
}

type Attachments struct {
	EnableAttachments  bool     `json:"enable_attachments"`
	UploadFormats      []string `json:"upload_formats"` // Options: image/gif, image/jpeg, image/png, image/webp, application/json, application/pdf, application/zip, audio/mpeg, audio/vorbis, video/mp4, text/plain, text/csv, text/html
	MaxSize            int64    `json:"max_size"`       // in byte
	StorageProviderID  string   `json:"storage_provider_id"`
	StoragePath        string   `json:"storage_path"`
	InlineImageDisplay bool     `json:"inline_image_display"` // a.k.a. "Image Board" mode
	DailyUploadLimit   int      `json:"daily_upload_limit"`
}

func (a *Attachments) GetMaxSize() (size int64) {
	if a.MaxSize <= 0 {
		a.MaxSize = DEFAULT_ATTACHMENT_MAX_SIZE
	}

	return a.MaxSize
}

func (a *Attachments) GetDailyUploadLimit() int {
	if a.DailyUploadLimit <= 0 {
		a.DailyUploadLimit = DEFAULT_ATTACHMENT_DAILY_UPLOAD_LIMIT
	}

	return a.DailyUploadLimit
}
