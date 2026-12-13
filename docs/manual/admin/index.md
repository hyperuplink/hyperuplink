# Administration

The _Administration_ menu appears for accounts with the admin role and holds
everything that configures the board through its interface. An account becomes
an administrator only on the host that runs the board, through the
`-create-user` and `-promote` flags, which is the one part of all this that
happens outside the interface and that is covered in the repository rather than
here.

![The administration page](admin.webp)

Everything on these pages is stored in the database rather than in the
configuration file. It takes effect immediately and survives a restart. The
configuration file instead holds what the board needs before it can read a
database at all, meaning the database itself, the cache, the storage providers
and the delivery targets, and the admin pages then point at those by name.

## Board

- [General]({{ manual "admin/general" }}) is the board's name, its base URL, the
  page sizes, and the About, Contact, Terms and Privacy pages.
- [Board settings]({{ manual "admin/board" }}) covers categories, forums, topic
  types, attachments, profiles and themes.

## People

- [Users]({{ manual "admin/users" }}) confirms, bans and deletes accounts.
- [Permissions]({{ manual "admin/permissions" }}) decides who may read, write
  and moderate where.

## Access

- [Authentication]({{ manual "admin/auth" }}) decides what counts as an address
  and which external providers may sign people in.
- [Communication]({{ manual "admin/comms" }}) picks which configured target is
  used for email and which one for XMPP.

## Monitoring

- [Moderation]({{ manual "moderation" }}) has the reports your users filed and
  the moderation log.
- [Logs]({{ manual "admin/logs" }}) is what your administrators did.
- [Health]({{ manual "admin/health" }}) reports what is wrong with the board's
  configuration.

The page itself: [Administration]({{ hrefTo "admin" }})
