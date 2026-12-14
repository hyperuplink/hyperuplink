# Health

The health page lists problems with the board's configuration, one fieldset per
problem, each explaining what's wrong and, where a page of the board fixes it,
with a button to that page.

![The health page](health.webp)

A board with no issues reports that, which is the result you want and the result
you get on a board that was set up carefully.

## Checks

It reports three issues. The first is an XMPP target configured with
`InsecureSkipVerify`, meaning certificate verification is switched off for that
connection. The flag exists so that a development server holding a self-signed
certificate can be reached at all, however on a live board it means anyone able
to intercept traffic between the board and the XMPP server may present a
certificate of their own and then read or alter everything crossing it, the
credentials included. The button takes you to [XMPP]({{ manual
"admin/comms/xmpp" }}), although the actual fix is in the board's configuration
file rather than on that page, since that is where targets are defined.

The second is an empty `OTPKey` in the `[Users]` section of the configuration
file, which leaves the secrets of [two-factor authentication]({{ manual
"account/twofactor" }}) unencrypted in the database, meaning that anyone who
reads a dump or a backup of it can generate every member's codes. Set the key to
at least 32 random bytes and restart the board, which then encrypts the stored
secrets. [Authentication]({{ manual "admin/auth" }}) explains how to generate
the key and where to keep it. A changed or lost key makes every encrypted secret
unreadable, and the affected members need an administrator to switch their
two-factor authentication off on [Users]({{ manual "admin/users" }}). This issue
has no button, since the fix is in the configuration file alone, and a board in
development mode doesn't report it.

The third is a member whose two-factor secret the configured `OTPKey` can't
decrypt, because the key was changed or emptied after the member turned
two-factor authentication on. The board's log lists those accounts at every
start, and a key that decrypts none of the stored secrets stops the start. Those
members can sign in with a recovery code, and the button takes you to [Users]({{
manual "admin/users" }}), where switching their two-factor authentication off
gets them in. Putting the original key back makes the secrets readable again.

Open the page after every change to the configuration file. The check runs when
the page is opened rather than on a schedule, and it reflects the board as it is
running at that moment.

The page itself: [Administration → Health]({{ hrefTo "admin/health" }})
