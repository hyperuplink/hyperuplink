# Attachments

Attachments decides whether your users may upload files at all, which files, and
where those files end up.

![The attachments page](attachments.webp)

- _Enable attachments_: adds the file field to the [editor]({{ manual "newpost"
  }}). With it off there's no field and no uploads.
- _Allowed upload formats_: a list of media types, and it works as a whitelist,
  so a file whose type isn't ticked is rejected however it happened to be named.
- _Max attachment size (bytes)_: in bytes, and anything above it is rejected.
- _Storage provider_: one of the providers from the board's configuration file,
  and _Storage path_ is the prefix inside it.
- _Inline image display_, which the page itself calls _"Image Board" mode_,
  renders image attachments underneath the post body instead of listing them as
  download links. Non-image attachments stay links either way.

A command that checks every upload before it's stored, such as a virus scanner,
isn't set on this page. The operator of the host sets it as `OnUploadHook` in
the `[Attachments]` section of the board's configuration file, because it runs
on the host with the board's permissions.

## Public storage and permissions

Where the storage provider you picked serves files publicly, the page shows a
warning. Attachment read permissions cannot be enforced against a public
provider, because everyone who guesses the URL downloads the file straight from
it without the board ever being asked.

A local provider is safe in this respect, because the board serves only profile
pictures and theme images under its public address and attachments only through
the permission check. A board whose categories are all readable by everyone
loses nothing by a public bucket either. A board with a members-only category,
however, needs either local storage or a private bucket, since the attachments
in that category are otherwise protected by nothing more than the length of
their filenames.

The page itself: [Administration → Board Settings → Attachments]({{ hrefTo
"admin/board/attachments" }})
