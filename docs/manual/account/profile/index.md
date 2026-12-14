# Profile

Your profile is what everyone else sees when they click your name, and this page
is where you set it.

![The profile page](profile.webp)

## Profile picture

The picture field only appears where the administrator enabled profile pictures
in [Profiles]({{ manual "admin/board/profiles" }}), and what you may upload, how
large it may be and what it gets converted to are all set there. Until you
upload one you get the board's default avatar, and a new upload replaces the old
picture, which is deleted from the storage.

## Signature

The signature is appended to every post you write, it is _Markdown_ like the
posts themselves, and the preview above the field shows what it looks like once
rendered. Keep in mind that it is repeated underneath every single post you
make, and what reads as witty once tends to read differently on the fortieth
reply of a long thread.

## Notifications

_Notify me when someone replies to a topic I posted in_ decides whether the
board tells you about new replies in threads you wrote in, whether you started
them or only replied to them. It is on by default, it applies per account rather
than per thread, and switching it off stops all of them.

Every reply notification ends with a link that opens a page with two buttons,
one that stops the notifications of that topic and one that stops all of them,
and nothing changes until you press one, since messaging apps open links for
their previews. The page works without signing in, and the link is bound to your
account and that topic. Email notifications have the same link in their
`List-Unsubscribe` header, which many mail programs show as an unsubscribe
button that opens the same page. The setting above switches back on what the
second button switched off. Every topic page has a button at its end that stops
the notifications of that topic or turns them on again, for topics you stopped
through a link as well. While the setting above is off, that button is replaced
by a link to this page.

Notifications go to the address you signed up with, over email or over XMPP
depending on which of the two it is, and they only go anywhere at all where the
administrator configured [delivery]({{ manual "admin/comms" }}). A board with
nothing configured sends nothing, and this checkbox then decides nothing.

The page itself: [Account → Profile]({{ hrefTo "account/profile" }})
