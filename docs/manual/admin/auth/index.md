# Authentication

Authentication decides what counts as an address on this board and which outside
services may vouch for a visitor.

![The authentication page](auth.webp)

## Supported address type

The dropdown decides what [sign-up]({{ manual "session" }}) accepts:

- _Email address only_: the ordinary case.
- _Jabber identifier (JID) only_: makes the board XMPP-native, and confirmation
  tokens as well as notifications are then sent over XMPP.
- _Email and JID_: accepts either of the two, and the sign-up form grows an
  _Address is a JID_ checkbox so that the user says which one they typed.

Pick the one you can deliver to. An address type the board has no matching
[target]({{ manual "admin/comms" }}) for means confirmation tokens that go
nowhere, and an account that cannot be confirmed is an account that cannot be
used.

## New accounts

Accounts younger than the days set under _New accounts_ get two limits. They can
post as many topics and replies per hour as the field next to it allows, and
they can't post links or images unless _New accounts may post links and images_
is checked. That rule covers new posts, edits, poll options and the signature,
and it keeps attachments off new posts as well. A link counts whether it's
written in Markdown or as a bare address. Administrators are exempt everywhere,
and moderators in the categories they moderate. A new board starts with seven
days and five posts an hour, and 0 days switches both limits off.

_Hold the first post of every account_ keeps the first topic or reply of an
account, whatever its age, out of sight until a moderator approves it in the
[moderation]({{ manual "moderation" }}) queue. Held posts don't show up in
lists, counts or the search, and their authors see their held replies at the end
of the topic. Once a post of an account is approved, its later posts appear at
once.

## Two-factor secrets

Every member who turns on [two-factor authentication]({{ manual
"account/twofactor" }}) has a secret stored in the database, and anyone who
reads that secret can generate the member's codes. The board encrypts these
secrets with `OTPKey` in the `[Users]` section of the configuration file.
There's no field for it on this page, because the board reads it from that file
at startup.

The key needs at least 32 bytes, and the board doesn't start with a shorter one.
Generate a random one, e.g. with `openssl rand -base64 48`, which prints 64
characters, put it into the configuration file and restart the board. At that
start the board encrypts the secrets stored so far, and from then on every new
secret is encrypted as it's saved. With an empty key nothing is encrypted, the
board runs as before, and only the [health page]({{ manual "admin/health" }})
shows a warning, in production mode. A production board therefore needs the key
set, or the encryption doesn't happen at all.

Treat the key like the database password, and keep a copy outside the host, in a
password manager or the secret store you use for the other credentials. Keep it
apart from the database backups, however. A backup that holds both the database
and the key holds everything needed to read the secrets, while a database dump
without the key gives nobody a single code.

The key can't be changed once secrets are encrypted with it, since the board has
no way to encrypt them again under a new one. A changed key that decrypts none
of the stored secrets stops the board at startup, with an error about the key in
the log. An empty key, or one that decrypts only some of the secrets, lets the
board start, and the health page and the log of every start list the members
whose secrets it can't read. Those members can still sign in with one of their
recovery codes. Putting the original key back makes their secrets readable
again. Where the key is lost for good:

1. Empty `OTPKey` and restart the board, which then starts and lists the
   affected members in its log.
2. Each of them signs in with a recovery code and switches two-factor
   authentication off on their account page, or an administrator uses _Reset
   2FA_ on [Users]({{ manual "admin/users" }}) for members without codes.
3. Once the health page no longer reports unreadable secrets, set a new key and
   restart, and the board encrypts the secrets stored in the meantime. The
   members can then turn two-factor authentication on again.

## Sign-in providers

The providers listed underneath are the OAuth providers from the board's
configuration file, shown with their type, client key and scopes so that you can
see what is loaded. They are read-only here, because they're read from that file
at startup. The secret field holds a placeholder rather than the real secret,
and there is nothing to read out of it.

Where providers are configured, their buttons appear underneath the sign-in and
sign-up forms. The board requires a provider to hand over an email address and
to confirm that it has been verified, and it rejects the sign-in otherwise. That
is the usual reason a configured provider lets nobody in.

The page itself: [Administration → Authentication]({{ hrefTo "admin/auth" }})
