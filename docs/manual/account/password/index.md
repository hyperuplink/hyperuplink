# Password

![The password page](password.webp)

Changing your password takes the current one plus the new one twice, and the
current one is asked for so that a browser someone left signed in cannot be used
to lock its owner out.

Where you have [two-factor authentication]({{ manual "account/twofactor" }})
switched on, the form asks for a current six-digit code as well, which closes
the same door from the other side. A session on its own is **not** enough to
change the password.

Your new password goes through the same check as at [sign-up]({{ manual
"session" }}), meaning that a password from the list of common passwords, your
username or the name of the board is rejected.

Changing the password signs you out of every other browser, while the one you
changed it in stays signed in. _Also revoke my API keys_ is checked by default
and revokes every key on the [API]({{ manual "account/api" }}) page as well,
which is what you want when you change the password because someone else might
know it. Unchecking it keeps the keys working. After five wrong current
passwords, further tries are delayed by up to a minute, and the same count
covers switching off two-factor authentication.

Passwords are stored hashed with Argon2id, and nobody with a copy of the
database reads them back out. The board itself has no way of telling you what
your old password was either.

The page itself: [Account → Security → Password]({{ hrefTo "account/password"
}})
