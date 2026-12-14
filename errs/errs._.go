package errs

import (
	"errors"

	glideserrs "xn--gckvb8fzb.com/glides/errs"
)

var (
	ErrNotImplemented          = glideserrs.ErrNotImplemented
	ErrConfigTypeUnsupported   = glideserrs.ErrConfigTypeUnsupported
	ErrNoRows                  = glideserrs.ErrNoRows
	ErrUniqueViolationOn       = glideserrs.ErrUniqueViolationOn
	ErrUnavailable             = glideserrs.ErrUnavailable
	ErrHashInvalid             = glideserrs.ErrHashInvalid
	ErrHashVariantIncompatible = glideserrs.ErrHashVariantIncompatible
	ErrHashVersionIncompatible = glideserrs.ErrHashVersionIncompatible
	ErrTargetIDNotFound        = glideserrs.ErrTargetIDNotFound
	ErrNoSuchTargetType        = glideserrs.ErrNoSuchTargetType
	ErrStorageIDNotFound       = glideserrs.ErrStorageIDNotFound
	ErrStorageTypeInvalid      = glideserrs.ErrStorageTypeInvalid
	ErrFilePathInvalid         = glideserrs.ErrFilePathInvalid
	ErrJobTypeInvalid          = glideserrs.ErrJobTypeInvalid
	ErrJobSubTypeInvalid       = glideserrs.ErrJobSubTypeInvalid
	ErrJobPayloadInvalid       = glideserrs.ErrJobPayloadInvalid
	ErrCronFunctionIDExists    = glideserrs.ErrCronFunctionIDExists
	ErrCronFunctionIDNotFound  = glideserrs.ErrCronFunctionIDNotFound
	ErrCronFunctionInvalid     = glideserrs.ErrCronFunctionInvalid
)

var (
	ErrUserIDNotFound error = newPublic(
		"err_user_id_not_found",
	)
	ErrPasswordWrong error = newPublic(
		"err_password_wrong",
	)
	ErrPasswordResetTokenWrong error = newPublic(
		"err_password_reset_token_wrong",
	)
	ErrIfaceTypeUnsupported error = errors.New(
		"err_iface_type_unsupported",
	)
	ErrRedisAddrsEmpty error = errors.New(
		"err_redis_addrs_empty",
	)
	ErrRedisAddrsMalformed error = errors.New(
		"err_redis_addrs_malformed",
	)
	ErrFormInvalid error = newPublic(
		"err_form_invalid",
	)
	ErrUsernamePasswordWrong error = newPublic(
		"username_password_wrong",
	)
	ErrEmailConfirmationTokenWrong error = newPublic(
		"email_confirmation_token_wrong",
	)
	ErrAccountUnconfirmed error = newPublic(
		"err_account_unconfirmed",
	)
	ErrUsernameRenamed error = newPublic(
		"err_username_renamed",
	)
	ErrOTPSecretUnreadable error = newPublic(
		"err_otp_secret_unreadable",
	)
	ErrPictureTooLarge error = newPublic(
		"picture_too_large",
	)
	ErrPictureUnreadable error = newPublic(
		"picture_unreadable",
	)
	ErrPictureFormatNotAllowed error = newPublic(
		"picture_format_not_allowed",
	)
	ErrInvalidUploadFormat error = newPublic(
		"invalid_upload_format",
	)
	ErrInvalidStorageProvider error = newPublic(
		"invalid_storage_provider",
	)
	ErrThemeStorageNotConfigured error = newPublic(
		"theme_storage_not_configured",
	)
	ErrInvalidTheme error = newPublic(
		"invalid_theme",
	)
	ErrInvalidColorscheme error = newPublic(
		"invalid_colorscheme",
	)
	ErrBannerUploadFailed error = newPublic(
		"banner_upload_failed",
	)
	ErrBannerAlreadySet error = newPublic(
		"banner_already_set",
	)
	ErrBannerFormatNotAllowed error = newPublic(
		"banner_format_not_allowed",
	)
	ErrFaviconUploadFailed error = newPublic(
		"favicon_upload_failed",
	)
	ErrFaviconAlreadySet error = newPublic(
		"favicon_already_set",
	)
	ErrFaviconFormatNotAllowed error = newPublic(
		"favicon_format_not_allowed",
	)
	ErrBackgroundUploadFailed error = newPublic(
		"background_upload_failed",
	)
	ErrBackgroundAlreadySet error = newPublic(
		"background_already_set",
	)
	ErrBackgroundFormatNotAllowed error = newPublic(
		"background_format_not_allowed",
	)
	ErrAttachmentTooLarge error = newPublic(
		"attachment_too_large",
	)
	ErrAttachmentUploadFailed error = newPublic(
		"attachment_upload_failed",
	)
	ErrAttachmentFormatNotAllowed error = newPublic(
		"attachment_format_not_allowed",
	)
	ErrAttachmentHookFailed error = newPublic(
		"attachment_hook_failed",
	)
	ErrAttachmentDuplicate error = newPublic(
		"attachment_duplicate",
	)
	ErrAttachmentNotFound error = newPublic(
		"attachment_not_found",
	)
	ErrAPIKeyInvalid error = newPublic(
		"err_apikey_invalid",
	)
	ErrPostEditedMeanwhile error = newPublic(
		"err_post_edited_meanwhile",
	)
	ErrTopicLocked error = newPublic(
		"err_topic_locked",
	)
	ErrAdminSelf error = newPublic(
		"err_admin_self",
	)
	ErrLastAdmin error = newPublic(
		"err_last_admin",
	)
	ErrAccountBanned error = newPublic(
		"err_account_banned",
	)
	ErrParentDeleted error = newPublic(
		"err_parent_deleted",
	)
	ErrTopicHasReplies error = newPublic(
		"err_topic_has_replies",
	)
	ErrForbidden error = newPublic(
		"err_forbidden",
	)
	ErrUnauthorized error = newPublic(
		"err_unauthorized",
	)
	ErrValidation error = errors.New(
		"validation",
	)
	ErrOTPAlreadyEnabled error = newPublic(
		"err_otp_already_enabled",
	)
	ErrOTPNotEnabled error = newPublic(
		"err_otp_not_enabled",
	)
	ErrRecoveryCodeWrong error = newPublic(
		"err_recovery_code_wrong",
	)
	ErrDeletedWithAccount error = newPublic(
		"err_deleted_with_account",
	)
	ErrSignupTooFast error = newPublic(
		"err_signup_too_fast",
	)
	ErrNewAccountLinks error = newPublic(
		"err_new_account_links",
	)
	ErrPostNotHeld error = newPublic(
		"err_post_not_held",
	)
	ErrUnsubscribeTokenWrong error = newPublic(
		"err_unsubscribe_token_wrong",
	)
	ErrOTPCodeWrong error = newPublic(
		"err_otp_code_wrong",
	)
	ErrOTPSetupExpired error = newPublic(
		"err_otp_setup_expired",
	)
	ErrOTPTooManyAttempts error = newPublic(
		"err_otp_too_many_attempts",
	)
	ErrOAuthFailed error = newPublic(
		"err_oauth_failed",
	)
	ErrOAuthNoEmail error = newPublic(
		"err_oauth_no_email",
	)
	ErrOAuthEmailUnverified error = newPublic(
		"err_oauth_email_unverified",
	)
	ErrOAuthAddressNotAllowed error = newPublic(
		"err_oauth_address_not_allowed",
	)
	ErrPollKindInvalid error = newPublic(
		"err_poll_kind_invalid",
	)
	ErrPollEnded error = newPublic(
		"err_poll_ended",
	)
	ErrPollSelectionInvalid error = newPublic(
		"err_poll_selection_invalid",
	)
	ErrPollNotAllowed error = newPublic(
		"err_poll_not_allowed",
	)
	ErrPollOptionsTooFew error = newPublic(
		"err_poll_options_too_few",
	)
	ErrPollOptionsTooMany error = newPublic(
		"err_poll_options_too_many",
	)
	ErrPollOptionTooLong error = newPublic(
		"err_poll_option_too_long",
	)
	ErrPollEndsAtInvalid error = newPublic(
		"err_poll_ends_at_invalid",
	)
	ErrPollEndsAtPast error = newPublic(
		"err_poll_ends_at_past",
	)
	ErrAuthenticationRequired error = newPublic(
		"err_authentication_required",
	)
	ErrOTPRequired error = newPublic(
		"err_otp_required",
	)
	ErrRateLimited error = newPublic(
		"err_rate_limited",
	)
	ErrInternal error = newPublic(
		"err_internal",
	)
	ErrAttachmentTooMany error = newPublic(
		"err_attachment_too_many",
	)
	ErrAttachmentQuotaExceeded error = newPublic(
		"err_attachment_quota_exceeded",
	)
	ErrAttachmentsDisabled error = newPublic(
		"err_attachments_disabled",
	)
	ErrReplyParentInvalid error = newPublic(
		"err_reply_parent_invalid",
	)
	ErrPicturesDisabled error = newPublic(
		"err_pictures_disabled",
	)
)
