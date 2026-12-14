# Users

Users lists every account with its username, its address and the five things you
can do to it.

![The users page](users.webp)

The state of an account is carried by how its name and address are styled, and
an account that is unconfirmed, banned or deleted reads differently from an
ordinary one without needing a column of its own.

- _Confirm_: activates an account without the user entering the token they were
  sent, which is what you reach for when the confirmation never arrived and the
  address is one you trust. Disabled on accounts that are confirmed already.
- _Ban_: opens a form with a reason and a duration, from one day to a year or
  until you lift it. A banned account is signed out on its next request, its API
  keys stop working, and signing in tells the member that the account is banned.
  A ban with an end is lifted by the board within five minutes of that end, and
  the list shows each ban's end and reason. _Unban_ lifts a ban at once.
- _Reset 2FA_: switches two-factor authentication off for a member who lost both
  the authenticator and the recovery codes, which also signs the member out
  everywhere and sends the member a notice. It appears only on accounts that
  have two-factor authentication on.
- _Delete_ removes the account.

All five are disabled or left out on your own account, and the board rejects a
ban or a deletion of your own account and of the last administrator who is
neither banned nor deleted. Every ban, unban, confirmation, deletion and
two-factor reset appears in [Logs]({{ manual "admin/logs" }}) with the account
and, for a ban, its end and reason.

The same five actions sit on each user's [profile]({{ manual "user" }}), under
_Administrate_, next to the group checkboxes that decide what that account may
do. The profile is, however, the better place to work from while you're reading
someone's posts and deciding what to do about them.

An account becomes an administrator through the `-create-user` and `-promote`
flags on the board's host and **not** through this page, and there is no button
here that grants the admin role.

The page itself: [Administration → Users]({{ hrefTo "admin/users" }})
