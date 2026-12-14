# Address

![The address page](address.webp)

Your address is where the board sends confirmations, password resets and reply
notifications, and depending on what the administrator allowed in
[Authentication]({{ manual "admin/auth" }}) it's an email address, a JID or
either one. This page shows the current one and takes a new one together with
your current password, plus a current code where you have two-factor
authentication switched on, and where the board accepts both kinds, _Address is
a JID_ marks the new one as a JID.

Your account keeps its address until you open the confirmation link sent to the
new one and press _Confirm_. Until then the page shows the new address as
waiting for confirmation, and every message still goes to the current one. That
link works once and expires after 24 hours, and the pending address is dropped
within an hour after that, or at once when the password or two-factor
authentication changes. The current address gets a notice that names the new one
when you ask for the change, and another one once the change is confirmed.

If another account holds the new address, the page shows the same message and no
message goes out, meaning that the page doesn't reveal which addresses are
registered. Another change can follow five minutes after the previous one at the
earliest, and wrong passwords are counted the same way as on the [password]({{
manual "account/password" }}) page.

The page itself: [Account → Security → Address]({{ hrefTo "account/address" }})
