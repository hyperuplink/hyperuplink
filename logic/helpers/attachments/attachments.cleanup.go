package attachments

import (
	"context"
	"path"

	"xn--gckvb8fzb.com/glides/runtime"
	"xn--gckvb8fzb.com/glides/services/storage"
	gh "xn--gckvb8fzb.com/hyperuplink/helpers"
)

const CleanupOrphansID string = "attachment_orphan_cleanup"

const CleanupOrphansSpec string = "15 * * * *"

const cleanupBatch = 500

func CleanupOrphans(ctx context.Context, rt *runtime.Runtime) (err error) {
	attachments, err := Settings(ctx, rt)
	if err != nil {
		return err
	}

	ids, err := gh.Repositories(rt).Attachment.OrphansOlderThanDay(ctx, cleanupBatch)
	if err != nil {
		return err
	}

	removed := 0
	for _, id := range ids {
		deleted, derr := gh.Repositories(rt).Attachment.DeleteOrphan(ctx, id)
		if derr != nil {
			return derr
		}
		if !deleted {
			continue
		}
		removed++

		if attachments.StorageProviderID != "" {
			if derr = storage.From(rt).DeleteFile(
				attachments.StorageProviderID,
				path.Join(attachments.StoragePath, id.String()),
			); derr != nil {
				rt.Warn("cleanup", "file of a deleted orphaned attachment not deleted", "attachment", id, "error", derr)
			}
		}
	}

	rt.Info("cleanup", "orphaned_attachments", "deleted", removed)

	return nil
}
