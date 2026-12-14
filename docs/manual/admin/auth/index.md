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
