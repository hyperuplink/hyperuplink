package helpers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"xn--gckvb8fzb.com/glides/runtime"
	logicattachments "xn--gckvb8fzb.com/hyperuplink/logic/helpers/attachments"
)

const AttachmentsFormField = logicattachments.FormField

func ProcessAttachments(
	rt *runtime.Runtime,
	c fiber.Ctx,
	authorID uuid.UUID,
) (ids []uuid.UUID, err error) {
	form, ferr := c.MultipartForm()
	if ferr != nil {
		return nil, nil
	}

	return logicattachments.StoreAll(c.Context(), rt, authorID, form.File[AttachmentsFormField])
}

func AttachmentCount(c fiber.Ctx) int {
	form, err := c.MultipartForm()
	if err != nil {
		return 0
	}
	n := 0
	for _, fh := range form.File[AttachmentsFormField] {
		if fh.Filename != "" && fh.Size > 0 {
			n++
		}
	}
	return n
}
