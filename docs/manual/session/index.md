# Signing up and signing in

Guests can read a board, however posting, voting and reporting all require an
account, and the _Account_ menu is where you get one.

## Signing up

![The sign-up form](signup.webp)

Sign-up asks for a username, an address and a password twice, and what counts as
an address depends on what the administrator allowed in [Authentication]({{
manual "admin/auth" }}): an email address, a _JID_ (an XMPP address), or either
one, in which case the _Address is a JID_ checkbox tells the board how to read
what you typed.

Passwords need 8 to 64 characters, and the board rejects one that's on its list
of about 65,000 common passwords, compared without regard to case, or that
equals your username or the name of the board. `Password1` and `qwerty123` are
turned down for that reason, and so is `vera2026` for a member named vera2026. A
sign-up sent within a few seconds of opening the form gets a message asking to
check the entries and send it again, which is the time a script takes, not a
person.

Once the form is submitted the board sends a confirmation link to the address
you gave it, and the account can't sign in until you open that link and press
_Confirm_. The link works once and expires after 24 hours, and the message also
has the token on its own, for pasting into the confirmation page when the link
doesn't open. If nothing turns up, and email being email it sometimes doesn't,
_Resend confirmation_ asks for the address and sends a new link, at most every
five minutes. An account that stays unconfirmed for a week is removed.

On a board whose administrator has configured neither email nor XMPP delivery
the token unfortunately goes nowhere at all, and the account then waits until an
administrator confirms it by hand in [Users]({{ manual "admin/users" }}). Hence
an open board needs delivery working before it opens sign-ups.

## Signing in

![The sign-in form](signin.webp)

Sign-in takes the username and the password, and never the address. The address
is only ever used for confirmation and for notifications. An account whose
password is on the list of common passwords still signs in, however the board
then shows a warning asking you to [change it]({{ manual "account/password" }}),
since accounts created before the check could choose any password.

After five wrong passwords for a username within 15 minutes, each further
attempt has to wait, a second at first and twice as long each time up to a
minute, and the form shows a message until then. The wait applies to the address
you sign in from, and to every address you haven't signed in from in the last 30
days, meaning that wrong passwords sent for your name from elsewhere don't delay
you where you've signed in before, and a completed password reset counts as such
a sign-in. When the board changed its rules for usernames, it renamed the
accounts whose names broke them, and signing in under the old name with the
right password puts the new name into the username field. You sign in with the
new name from then on.

Where the administrator configured OAuth providers, buttons for them appear
underneath the form. Signing in through one of them requires the provider to
give an email address **and** to confirm that it has been verified, which GitHub
and Google do, while Facebook, Slack and Reddit don't, and sign-ins through
those are rejected. An address that belongs to an account on the board signs you
into that account, unless the account is banned, and any other address gets a
new account with a name taken from the provider. A board that takes only JIDs
creates no accounts this way.

## Forgotten passwords

![The password reset form](forgot.webp)

_Forgot password?_ on the sign-in form asks for the address of your account, and
if a confirmed account has that address, the board sends a link there for
choosing a new password. The page shows the same message whether the address
belongs to an account or not. The link works once and expires after an hour, and
a second request within five minutes sends nothing new. The new password goes
through the same check as at sign-up, and setting it signs you out everywhere
and revokes your [API keys]({{ manual "account/api" }}). Two-factor
authentication stays on, meaning that the next sign-in still needs a code.

## Two-factor authentication

If you turned on [two-factor authentication]({{ manual "account/twofactor" }}),
signing in stops after the password and asks for the six-digit code from your
authenticator app before it finishes. Too many wrong codes in a row abandon the
attempt and send you back to the start. Where the authenticator is gone, one of
the recovery codes you got when you turned it on works in place of the code,
once each, and without either an administrator can switch two-factor
authentication off on [Users]({{ manual "admin/users" }}).

## Signing out

_Account_ → _Sign-Out_ ends the session in the browser you clicked it in, and
where you signed in through an external provider it also closes the board's side
of that provider's session. Other browsers you're signed in with are left alone,
and a session you abandoned on a machine you no longer have stays open until it
expires, unless you change your password or switch two-factor authentication on
or off, which signs out every browser except the one you did it in.
